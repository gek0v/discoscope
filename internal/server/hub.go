package server

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"discoscope/internal/telemetry"
	"github.com/coder/websocket"
)

// wsClient represents a single connected WebSocket client session.
type wsClient struct {
	hub    *Hub
	conn   *websocket.Conn
	sendCh chan []byte
	done   chan struct{}
	once   sync.Once
}

func (c *wsClient) close() {
	c.once.Do(func() {
		close(c.done)
		if c.conn != nil {
			_ = c.conn.Close(websocket.StatusNormalClosure, "connection closed")
		}
	})
}

func (c *wsClient) writePump(ctx context.Context) {
	defer c.hub.Unregister(c)

	for {
		select {
		case <-ctx.Done():
			return
		case <-c.done:
			return
		case msg := <-c.sendCh:
			writeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			err := c.conn.Write(writeCtx, websocket.MessageText, msg)
			cancel()
			if err != nil {
				return
			}
		}
	}
}

func (c *wsClient) readPump(ctx context.Context) {
	defer c.hub.Unregister(c)

	for {
		_, _, err := c.conn.Read(ctx)
		if err != nil {
			return
		}
	}
}

// Hub manages WebSocket client registrations and broadcasts differential I/O telemetry.
type Hub struct {
	mu       sync.RWMutex
	clients  map[*wsClient]struct{}
	manager  *telemetry.Manager
	interval time.Duration

	ctx      context.Context
	cancel   context.CancelFunc
	done     chan struct{}
	stopOnce sync.Once
}

// NewHub constructs a new WebSocket Fan-Out Hub.
func NewHub(mgr *telemetry.Manager, interval time.Duration) *Hub {
	if interval <= 0 {
		interval = 1 * time.Second
	}

	return &Hub{
		clients:  make(map[*wsClient]struct{}),
		manager:  mgr,
		interval: interval,
		done:     make(chan struct{}),
	}
}

// Start launches the background polling and broadcasting loop.
func (h *Hub) Start(ctx context.Context) {
	h.mu.Lock()
	if h.ctx != nil {
		h.mu.Unlock()
		return
	}
	h.ctx, h.cancel = context.WithCancel(ctx)
	h.mu.Unlock()

	go h.run()
}

// Stop cleanly terminates the hub background loop and disconnects all clients.
func (h *Hub) Stop() {
	h.stopOnce.Do(func() {
		h.mu.Lock()
		started := h.ctx != nil
		if started && h.cancel != nil {
			h.cancel()
		}
		h.mu.Unlock()

		h.closeAll()
		if started {
			<-h.done
		}
	})
}

// ClientCount returns the current number of actively connected WebSocket clients.
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// Register adds a client to the hub.
func (h *Hub) Register(c *wsClient) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

// Unregister removes a client from the hub and closes its connection.
func (h *Hub) Unregister(c *wsClient) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
	c.close()
}

// Broadcast sends a byte payload to all active clients. Slow or blocked clients are dropped.
func (h *Hub) Broadcast(data []byte) {
	h.mu.RLock()
	clients := make([]*wsClient, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.RUnlock()

	for _, c := range clients {
		select {
		case <-c.done:
			// client already closed
		case c.sendCh <- data:
			// queued successfully
		default:
			// Slow or blocked client: unregister asynchronously to avoid blocking the hub
			go h.Unregister(c)
		}
	}
}

func (h *Hub) closeAll() {
	h.mu.Lock()
	clients := make([]*wsClient, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.clients = make(map[*wsClient]struct{})
	h.mu.Unlock()

	for _, c := range clients {
		c.close()
	}
}

func (h *Hub) run() {
	defer close(h.done)

	ticker := time.NewTicker(h.interval)
	defer ticker.Stop()

	for {
		select {
		case <-h.ctx.Done():
			h.closeAll()
			return
		case <-ticker.C:
			// Critical ADR CPU Optimization:
			// Only sample I/O metrics when there is at least 1 active WebSocket client.
			// When client count is 0, do NOT invoke telemetry collection (0% CPU overhead).
			if h.ClientCount() == 0 {
				continue
			}

			if h.manager == nil {
				continue
			}

			snapshot := h.manager.CollectGrouped()
			data, err := json.Marshal(snapshot)
			if err != nil {
				continue
			}

			h.Broadcast(data)
		}
	}
}

// HandleWS upgrades the HTTP connection to a WebSocket and registers the client with the hub.
func (h *Hub) HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		http.Error(w, "Failed to accept websocket: "+err.Error(), http.StatusBadRequest)
		return
	}

	client := &wsClient{
		hub:    h,
		conn:   conn,
		sendCh: make(chan []byte, 32),
		done:   make(chan struct{}),
	}

	h.Register(client)

	// Send latest telemetry snapshot immediately on connection if available
	if h.manager != nil {
		latest := h.manager.LatestGrouped()
		if len(latest) == 0 {
			latest = h.manager.Latest()
		}
		if len(latest) > 0 {
			if data, err := json.Marshal(latest); err == nil {
				select {
				case client.sendCh <- data:
				default:
				}
			}
		}
	}

	go client.writePump(r.Context())
	client.readPump(r.Context())
}
