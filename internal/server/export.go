package server

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"

	"discoscope/internal/scanner"
)

// FormatBytes formats a byte count into a human-readable string matching DiscoScope frontend conventions.
func FormatBytes(bytes int64) string {
	if bytes <= 0 {
		return "0 B"
	}
	const k = 1024.0
	sizes := []string{"B", "KB", "MB", "GB", "TB", "PB"}
	b := float64(bytes)
	i := int(math.Floor(math.Log(b) / math.Log(k)))
	if i < 0 {
		i = 0
	}
	if i >= len(sizes) {
		i = len(sizes) - 1
	}
	val := b / math.Pow(k, float64(i))
	formatted := fmt.Sprintf("%.2f", val)
	parsed, err := strconv.ParseFloat(formatted, 64)
	if err == nil {
		formatted = strconv.FormatFloat(parsed, 'f', -1, 64)
	}
	return fmt.Sprintf("%s %s", formatted, sizes[i])
}

// ExportJSON writes the full hierarchy of node as formatted indented JSON to w.
func ExportJSON(node *scanner.Node, w io.Writer) error {
	if node == nil {
		return errors.New("cannot export nil node to JSON")
	}
	return ExportDTOJSON(node.ToDTO(-1), w)
}

// ExportDTOJSON writes the NodeDTO hierarchy as formatted indented JSON to w.
func ExportDTOJSON(dto *scanner.NodeDTO, w io.Writer) error {
	if dto == nil {
		return errors.New("cannot export nil NodeDTO to JSON")
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(dto)
}

// ExportJSONFile writes the full hierarchy of node as formatted JSON to the designated file path.
func ExportJSONFile(node *scanner.Node, filePath string) error {
	if node == nil {
		return errors.New("cannot export nil node to JSON file")
	}
	dir := filepath.Dir(filePath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory for JSON export: %w", err)
		}
	}
	f, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create JSON export file: %w", err)
	}
	defer f.Close()

	if err := ExportJSON(node, f); err != nil {
		return err
	}
	return f.Sync()
}

// ExportCSV writes the full hierarchy of node as tabular CSV to w.
func ExportCSV(node *scanner.Node, w io.Writer) error {
	if node == nil {
		return errors.New("cannot export nil node to CSV")
	}
	writer := csv.NewWriter(w)
	header := []string{"Ruta", "Nombre", "Tipo", "Tamano_Bytes", "Tamano_Legible", "Archivos", "Carpetas"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	var writeNode func(n *scanner.Node) error
	writeNode = func(n *scanner.Node) error {
		if n == nil {
			return nil
		}
		tipo := "Archivo"
		if n.IsDir {
			tipo = "Directorio"
		}
		record := []string{
			n.Path,
			n.Name,
			tipo,
			strconv.FormatInt(n.Size, 10),
			FormatBytes(n.Size),
			strconv.FormatInt(n.FileCount, 10),
			strconv.FormatInt(n.DirCount, 10),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
		for _, child := range n.Children {
			if err := writeNode(child); err != nil {
				return err
			}
		}
		return nil
	}

	if err := writeNode(node); err != nil {
		return fmt.Errorf("failed to write CSV records: %w", err)
	}

	writer.Flush()
	return writer.Error()
}

// ExportDTOCSV writes the NodeDTO hierarchy as tabular CSV to w.
func ExportDTOCSV(dto *scanner.NodeDTO, w io.Writer) error {
	if dto == nil {
		return errors.New("cannot export nil NodeDTO to CSV")
	}
	writer := csv.NewWriter(w)
	header := []string{"Ruta", "Nombre", "Tipo", "Tamano_Bytes", "Tamano_Legible", "Archivos", "Carpetas"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	var writeDTO func(d *scanner.NodeDTO) error
	writeDTO = func(d *scanner.NodeDTO) error {
		if d == nil {
			return nil
		}
		tipo := "Archivo"
		if d.IsDir {
			tipo = "Directorio"
		}
		record := []string{
			d.Path,
			d.Name,
			tipo,
			strconv.FormatInt(d.Size, 10),
			FormatBytes(d.Size),
			strconv.FormatInt(d.FileCount, 10),
			strconv.FormatInt(d.DirCount, 10),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
		for _, child := range d.Children {
			if err := writeDTO(child); err != nil {
				return err
			}
		}
		return nil
	}

	if err := writeDTO(dto); err != nil {
		return fmt.Errorf("failed to write CSV records: %w", err)
	}

	writer.Flush()
	return writer.Error()
}

// ExportCSVFile writes the full hierarchy of node as tabular CSV to the designated file path.
func ExportCSVFile(node *scanner.Node, filePath string) error {
	if node == nil {
		return errors.New("cannot export nil node to CSV file")
	}
	dir := filepath.Dir(filePath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory for CSV export: %w", err)
		}
	}
	f, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create CSV export file: %w", err)
	}
	defer f.Close()

	if err := ExportCSV(node, f); err != nil {
		return err
	}
	return f.Sync()
}
