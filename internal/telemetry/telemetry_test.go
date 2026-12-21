package telemetry

import (
	"context"
	"math"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestDifferentialCalculationAndPercentages(t *testing.T) {
	t0 := time.Now()
	t1 := t0.Add(2 * time.Second)

	var currentSample []RawProcessIO
	collector := func() ([]RawProcessIO, error) {
		return currentSample, nil
	}

	mgr := NewManagerWithCollector(collector)

	// Sample 1: Baseline
	currentSample = []RawProcessIO{
		{PID: 100, Name: "procA.exe", ReadBytes: 1000, WriteBytes: 2000, SampleTime: t0},
		{PID: 200, Name: "procB.exe", ReadBytes: 5000, WriteBytes: 5000, SampleTime: t0},
	}

	res1 := mgr.Collect()
	if len(res1) != 2 {
		t.Fatalf("expected 2 processes, got %d", len(res1))
	}
	// On first sample, differential rates should be 0
	for _, p := range res1 {
		if p.ReadBytesSec != 0 || p.WriteBytesSec != 0 || p.PercentIO != 0 {
			t.Errorf("expected 0 differential rates on first sample, got %+v", p)
		}
	}

	// Sample 2: 2 seconds later
	// procA: read +2000 bytes (1000 B/s), write +4000 bytes (2000 B/s) => total IO rate = 3000 B/s
	// procB: read +1000 bytes (500 B/s), write +1000 bytes (500 B/s) => total IO rate = 1000 B/s
	// Total system IO rate = 4000 B/s
	// procA %IO = 3000/4000 = 75.0%
	// procB %IO = 1000/4000 = 25.0%
	currentSample = []RawProcessIO{
		{PID: 100, Name: "procA.exe", ReadBytes: 3000, WriteBytes: 6000, SampleTime: t1},
		{PID: 200, Name: "procB.exe", ReadBytes: 6000, WriteBytes: 6000, SampleTime: t1},
	}

	res2 := mgr.Collect()
	if len(res2) != 2 {
		t.Fatalf("expected 2 processes, got %d", len(res2))
	}

	// procA should be first because 3000 B/s > 1000 B/s
	if res2[0].PID != 100 {
		t.Errorf("expected procA (PID 100) first, got PID %d", res2[0].PID)
	}
	if res2[0].ReadBytesSec != 1000 {
		t.Errorf("expected procA ReadBytesSec 1000, got %d", res2[0].ReadBytesSec)
	}
	if res2[0].WriteBytesSec != 2000 {
		t.Errorf("expected procA WriteBytesSec 2000, got %d", res2[0].WriteBytesSec)
	}
	if math.Abs(res2[0].PercentIO-75.0) > 0.001 {
		t.Errorf("expected procA PercentIO 75.0, got %f", res2[0].PercentIO)
	}

	// procB should be second
	if res2[1].PID != 200 {
		t.Errorf("expected procB (PID 200) second, got PID %d", res2[1].PID)
	}
	if res2[1].ReadBytesSec != 500 {
		t.Errorf("expected procB ReadBytesSec 500, got %d", res2[1].ReadBytesSec)
	}
	if res2[1].WriteBytesSec != 500 {
		t.Errorf("expected procB WriteBytesSec 500, got %d", res2[1].WriteBytesSec)
	}
	if math.Abs(res2[1].PercentIO-25.0) > 0.001 {
		t.Errorf("expected procB PercentIO 25.0, got %f", res2[1].PercentIO)
	}
}

func TestTerminatedProcessesCleanup(t *testing.T) {
	t0 := time.Now()
	t1 := t0.Add(time.Second)

	var currentSample []RawProcessIO
	mgr := NewManagerWithCollector(func() ([]RawProcessIO, error) {
		return currentSample, nil
	})

	// Sample 1: PIDs 10, 20, 30
	currentSample = []RawProcessIO{
		{PID: 10, Name: "p1", ReadBytes: 100, WriteBytes: 100, SampleTime: t0},
		{PID: 20, Name: "p2", ReadBytes: 200, WriteBytes: 200, SampleTime: t0},
		{PID: 30, Name: "p3", ReadBytes: 300, WriteBytes: 300, SampleTime: t0},
	}
	mgr.Collect()

	mgr.mu.RLock()
	histLen1 := len(mgr.history)
	mgr.mu.RUnlock()
	if histLen1 != 3 {
		t.Fatalf("expected history length 3, got %d", histLen1)
	}

	// Sample 2: PID 20 and 30 exited, only PID 10 remains, and PID 40 is new
	currentSample = []RawProcessIO{
		{PID: 10, Name: "p1", ReadBytes: 200, WriteBytes: 200, SampleTime: t1},
		{PID: 40, Name: "p4", ReadBytes: 400, WriteBytes: 400, SampleTime: t1},
	}
	mgr.Collect()

	mgr.mu.RLock()
	defer mgr.mu.RUnlock()
	if len(mgr.history) != 2 {
		t.Fatalf("expected history length 2, got %d", len(mgr.history))
	}
	if _, ok := mgr.history[20]; ok {
		t.Errorf("PID 20 should have been purged from history")
	}
	if _, ok := mgr.history[30]; ok {
		t.Errorf("PID 30 should have been purged from history")
	}
	if _, ok := mgr.history[10]; !ok {
		t.Errorf("PID 10 should still be in history")
	}
	if _, ok := mgr.history[40]; !ok {
		t.Errorf("PID 40 should be in history")
	}
}

func TestManagerBackgroundExecution(t *testing.T) {
	t0 := time.Now()
	mgr := NewManagerWithCollector(func() ([]RawProcessIO, error) {
		return []RawProcessIO{
			{PID: 1, Name: "system", ReadBytes: 500, WriteBytes: 500, SampleTime: t0},
		}, nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mgr.Start(ctx, 10*time.Millisecond)

	time.Sleep(30 * time.Millisecond)
	latest := mgr.Latest()
	if len(latest) != 1 {
		t.Fatalf("expected at least 1 process in Latest(), got %d", len(latest))
	}
	if latest[0].PID != 1 {
		t.Errorf("expected PID 1, got %d", latest[0].PID)
	}

	mgr.Stop()
}

func TestNativeCollectorIntegration(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Skipping native Windows collector integration test on non-windows platform")
	}

	raws, err := getRawProcessIO()
	if err != nil {
		t.Fatalf("getRawProcessIO failed: %v", err)
	}

	if len(raws) == 0 {
		t.Fatalf("expected at least one process returned from getRawProcessIO on Windows")
	}

	foundNonEmptyName := false
	for _, p := range raws {
		if p.Name != "" {
			foundNonEmptyName = true
		}
		if p.PID == 0 {
			t.Errorf("PID 0 should have been skipped in results")
		}
	}

	if !foundNonEmptyName {
		t.Errorf("expected at least one process to have a non-empty name")
	}

	// Verify Manager integration with real system collector
	mgr := NewManager()
	s1 := mgr.Collect()
	if len(s1) == 0 {
		t.Fatalf("manager.Collect returned 0 processes")
	}

	time.Sleep(100 * time.Millisecond)
	s2 := mgr.Collect()
	if len(s2) == 0 {
		t.Fatalf("second manager.Collect returned 0 processes")
	}

	// Verify sorting: s2 should be sorted descending by total IO rate
	for i := range len(s2) - 1 {
		rateI := s2[i].ReadBytesSec + s2[i].WriteBytesSec
		rateJ := s2[i+1].ReadBytesSec + s2[i+1].WriteBytesSec
		if rateI < rateJ {
			t.Errorf("results not sorted descending at index %d: %d < %d", i, rateI, rateJ)
			break
		}
	}
}

func TestGroupByExecutable(t *testing.T) {
	// Simulated processes with repeated names:
	// 3 chrome.exe, 2 node.exe, 1 svchost.exe
	procs := []ProcessIO{
		{
			PID:             1001,
			Name:            `C:\Program Files\Google\Chrome\Application\chrome.exe`,
			ReadBytesSec:    100,
			WriteBytesSec:   200,
			TotalReadBytes:  1000,
			TotalWriteBytes: 2000,
			PercentIO:       10.0,
		},
		{
			PID:             1002,
			Name:            `chrome.exe`,
			ReadBytesSec:    300,
			WriteBytesSec:   400,
			TotalReadBytes:  3000,
			TotalWriteBytes: 4000,
			PercentIO:       20.0,
		},
		{
			PID:             1003,
			Name:            `CHROME.EXE`,
			ReadBytesSec:    600,
			WriteBytesSec:   800,
			TotalReadBytes:  6000,
			TotalWriteBytes: 8000,
			PercentIO:       30.0,
		},
		{
			PID:             2001,
			Name:            `C:\Program Files\nodejs\node.exe`,
			ReadBytesSec:    50,
			WriteBytesSec:   50,
			TotalReadBytes:  500,
			TotalWriteBytes: 500,
			PercentIO:       5.0,
		},
		{
			PID:             2002,
			Name:            `node.exe`,
			ReadBytesSec:    25,
			WriteBytesSec:   75,
			TotalReadBytes:  250,
			TotalWriteBytes: 750,
			PercentIO:       5.0,
		},
		{
			PID:             3001,
			Name:            `C:\Windows\System32\svchost.exe`,
			ReadBytesSec:    10,
			WriteBytesSec:   20,
			TotalReadBytes:  100,
			TotalWriteBytes: 200,
			PercentIO:       1.0,
		},
	}

	grouped := GroupByExecutable(procs)

	// Verify count of grouped items: 3 executables (chrome.exe, node.exe, svchost.exe)
	if len(grouped) != 3 {
		t.Fatalf("expected 3 grouped executables, got %d", len(grouped))
	}

	// Rates:
	// chrome.exe: ReadBytesSec = 100+300+600 = 1000, WriteBytesSec = 200+400+800 = 1400 => Total = 2400
	// node.exe: ReadBytesSec = 50+25 = 75, WriteBytesSec = 50+75 = 125 => Total = 200
	// svchost.exe: ReadBytesSec = 10, WriteBytesSec = 20 => Total = 30
	// Descending order must be: chrome.exe, node.exe, svchost.exe

	// Check first: chrome.exe
	g0 := grouped[0]
	if strings.ToLower(g0.Name) != "chrome.exe" {
		t.Errorf("expected first group to be chrome.exe, got %s", g0.Name)
	}
	if g0.ProcessCount != 3 {
		t.Errorf("expected chrome.exe ProcessCount 3, got %d", g0.ProcessCount)
	}
	if len(g0.PIDs) != 3 || g0.PIDs[0] != 1001 || g0.PIDs[1] != 1002 || g0.PIDs[2] != 1003 {
		t.Errorf("expected chrome.exe PIDs [1001 1002 1003], got %v", g0.PIDs)
	}
	if g0.PID != 1001 {
		t.Errorf("expected chrome.exe PID 1001, got %d", g0.PID)
	}
	if g0.ReadBytesSec != 1000 {
		t.Errorf("expected chrome.exe ReadBytesSec 1000, got %d", g0.ReadBytesSec)
	}
	if g0.WriteBytesSec != 1400 {
		t.Errorf("expected chrome.exe WriteBytesSec 1400, got %d", g0.WriteBytesSec)
	}
	if g0.TotalReadBytes != 10000 {
		t.Errorf("expected chrome.exe TotalReadBytes 10000, got %d", g0.TotalReadBytes)
	}
	if g0.TotalWriteBytes != 14000 {
		t.Errorf("expected chrome.exe TotalWriteBytes 14000, got %d", g0.TotalWriteBytes)
	}
	if math.Abs(g0.PercentIO-60.0) > 0.001 {
		t.Errorf("expected chrome.exe PercentIO 60.0, got %f", g0.PercentIO)
	}

	// Check second: node.exe
	g1 := grouped[1]
	if strings.ToLower(g1.Name) != "node.exe" {
		t.Errorf("expected second group to be node.exe, got %s", g1.Name)
	}
	if g1.ProcessCount != 2 {
		t.Errorf("expected node.exe ProcessCount 2, got %d", g1.ProcessCount)
	}
	if len(g1.PIDs) != 2 || g1.PIDs[0] != 2001 || g1.PIDs[1] != 2002 {
		t.Errorf("expected node.exe PIDs [2001 2002], got %v", g1.PIDs)
	}
	if g1.PID != 2001 {
		t.Errorf("expected node.exe PID 2001, got %d", g1.PID)
	}
	if g1.ReadBytesSec != 75 {
		t.Errorf("expected node.exe ReadBytesSec 75, got %d", g1.ReadBytesSec)
	}
	if g1.WriteBytesSec != 125 {
		t.Errorf("expected node.exe WriteBytesSec 125, got %d", g1.WriteBytesSec)
	}
	if g1.TotalReadBytes != 750 {
		t.Errorf("expected node.exe TotalReadBytes 750, got %d", g1.TotalReadBytes)
	}
	if g1.TotalWriteBytes != 1250 {
		t.Errorf("expected node.exe TotalWriteBytes 1250, got %d", g1.TotalWriteBytes)
	}
	if math.Abs(g1.PercentIO-10.0) > 0.001 {
		t.Errorf("expected node.exe PercentIO 10.0, got %f", g1.PercentIO)
	}

	// Check third: svchost.exe
	g2 := grouped[2]
	if strings.ToLower(g2.Name) != "svchost.exe" {
		t.Errorf("expected third group to be svchost.exe, got %s", g2.Name)
	}
	if g2.ProcessCount != 1 {
		t.Errorf("expected svchost.exe ProcessCount 1, got %d", g2.ProcessCount)
	}
	if len(g2.PIDs) != 1 || g2.PIDs[0] != 3001 {
		t.Errorf("expected svchost.exe PIDs [3001], got %v", g2.PIDs)
	}
	if g2.PID != 3001 {
		t.Errorf("expected svchost.exe PID 3001, got %d", g2.PID)
	}
	if g2.ReadBytesSec != 10 {
		t.Errorf("expected svchost.exe ReadBytesSec 10, got %d", g2.ReadBytesSec)
	}
	if g2.WriteBytesSec != 20 {
		t.Errorf("expected svchost.exe WriteBytesSec 20, got %d", g2.WriteBytesSec)
	}
	if g2.TotalReadBytes != 100 {
		t.Errorf("expected svchost.exe TotalReadBytes 100, got %d", g2.TotalReadBytes)
	}
	if g2.TotalWriteBytes != 200 {
		t.Errorf("expected svchost.exe TotalWriteBytes 200, got %d", g2.TotalWriteBytes)
	}
	if math.Abs(g2.PercentIO-1.0) > 0.001 {
		t.Errorf("expected svchost.exe PercentIO 1.0, got %f", g2.PercentIO)
	}

	// Verify sorting descending order
	for i := range len(grouped) - 1 {
		rateI := grouped[i].ReadBytesSec + grouped[i].WriteBytesSec
		rateJ := grouped[i+1].ReadBytesSec + grouped[i+1].WriteBytesSec
		if rateI < rateJ {
			t.Errorf("grouped results not sorted descending at index %d: %d < %d", i, rateI, rateJ)
		}
	}
}

func TestGroupByExecutableCrossPlatformPaths(t *testing.T) {
	procs := []ProcessIO{
		{PID: 1, Name: `/usr/bin/node`, ReadBytesSec: 100},
		{PID: 2, Name: `C:\Program Files\nodejs\node`, ReadBytesSec: 200},
		{PID: 3, Name: `/opt/app/worker/`, ReadBytesSec: 50},
		{PID: 4, Name: `worker`, ReadBytesSec: 25},
	}

	grouped := GroupByExecutable(procs)
	if len(grouped) != 2 {
		t.Fatalf("expected 2 grouped executables, got %d (%+v)", len(grouped), grouped)
	}
	if grouped[0].Name != "node" || grouped[0].ProcessCount != 2 || grouped[0].ReadBytesSec != 300 {
		t.Errorf("unexpected first group: %+v", grouped[0])
	}
	if grouped[1].Name != "worker" || grouped[1].ProcessCount != 2 || grouped[1].ReadBytesSec != 75 {
		t.Errorf("unexpected second group: %+v", grouped[1])
	}
}

func TestSnapshotSupportedAndUnsupported(t *testing.T) {
	t0 := time.Now()
	call := 0
	mgr := NewManagerWithCollector(func() ([]RawProcessIO, error) {
		call++
		if call == 1 {
			return []RawProcessIO{
				{PID: 10, Name: "proc1", ReadBytes: 0, WriteBytes: 0, SampleTime: t0},
				{PID: 20, Name: "proc2", ReadBytes: 0, WriteBytes: 0, SampleTime: t0},
			}, nil
		}
		return []RawProcessIO{
			{PID: 10, Name: "proc1", ReadBytes: 1048576, WriteBytes: 2097152, SampleTime: t0.Add(time.Second)},
			{PID: 20, Name: "proc2", ReadBytes: 1024, WriteBytes: 0, SampleTime: t0.Add(time.Second)},
		}, nil
	})

	snap := mgr.Snapshot(context.Background(), 20*time.Millisecond, 1, true)
	if !snap.IOTelemetrySupported {
		t.Fatalf("expected IOTelemetrySupported=true")
	}
	if len(snap.TopIOProcesses) != 1 {
		t.Fatalf("expected topN=1 process, got %d", len(snap.TopIOProcesses))
	}
	if snap.TopIOProcesses[0].PID != 10 {
		t.Fatalf("expected PID 10 first, got %d", snap.TopIOProcesses[0].PID)
	}
	if snap.TopIOProcesses[0].ReadMBPerSec != 1 || snap.TopIOProcesses[0].WriteMBPerSec != 2 {
		t.Fatalf("expected 1 MB/s read and 2 MB/s write, got %+v", snap.TopIOProcesses[0])
	}

	// Unsupported platform behavior: returns cleanly without error or waiting
	unsupported := mgr.Snapshot(context.Background(), 5*time.Second, 10, false)
	if unsupported.IOTelemetrySupported {
		t.Fatalf("expected IOTelemetrySupported=false")
	}
	if len(unsupported.TopIOProcesses) != 0 {
		t.Fatalf("expected 0 processes when unsupported, got %d", len(unsupported.TopIOProcesses))
	}
	if unsupported.Note == "" {
		t.Fatalf("expected informative note when telemetry unsupported")
	}
}
