package server

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"discoscope/internal/scanner"
)

func TestFormatBytes(t *testing.T) {
	cases := []struct {
		input    int64
		expected string
	}{
		{0, "0 B"},
		{-10, "0 B"},
		{1, "1 B"},
		{100, "100 B"},
		{1023, "1023 B"},
		{1024, "1 KB"},
		{1536, "1.5 KB"},
		{2048, "2 KB"},
		{1048576, "1 MB"},
		{1500000, "1.43 MB"},
		{1073741824, "1 GB"},
		{1099511627776, "1 TB"},
	}

	for _, tc := range cases {
		got := FormatBytes(tc.input)
		if got != tc.expected {
			t.Errorf("FormatBytes(%d) = %q, expected %q", tc.input, got, tc.expected)
		}
	}
}

func buildTestTree() *scanner.Node {
	root := &scanner.Node{
		Name:      "root",
		Path:      "/test/root",
		IsDir:     true,
		Size:      3000,
		FileCount: 2,
		DirCount:  1,
		ModTime:   time.Now(),
		Children: []*scanner.Node{
			{
				Name:      "sub",
				Path:      "/test/root/sub",
				IsDir:     true,
				Size:      1000,
				FileCount: 1,
				DirCount:  0,
				ModTime:   time.Now(),
				Children: []*scanner.Node{
					{
						Name:      "file2.txt",
						Path:      "/test/root/sub/file2.txt",
						IsDir:     false,
						Size:      1000,
						FileCount: 1,
						DirCount:  0,
						ModTime:   time.Now(),
					},
				},
			},
			{
				Name:      "file1.txt",
				Path:      "/test/root/file1.txt",
				IsDir:     false,
				Size:      2000,
				FileCount: 1,
				DirCount:  0,
				ModTime:   time.Now(),
			},
		},
	}
	return root
}

func TestExportJSON(t *testing.T) {
	root := buildTestTree()

	var buf bytes.Buffer
	if err := ExportJSON(root, &buf); err != nil {
		t.Fatalf("ExportJSON failed: %v", err)
	}

	var dto scanner.NodeDTO
	if err := json.Unmarshal(buf.Bytes(), &dto); err != nil {
		t.Fatalf("Unmarshal exported JSON failed: %v", err)
	}

	if dto.Name != "root" || dto.Size != 3000 || len(dto.Children) != 2 {
		t.Errorf("unexpected DTO content: %+v", dto)
	}

	// Verify error on nil
	if err := ExportJSON(nil, &buf); err == nil {
		t.Error("expected error exporting nil node")
	}
}

func TestExportCSV(t *testing.T) {
	root := buildTestTree()

	var buf bytes.Buffer
	if err := ExportCSV(root, &buf); err != nil {
		t.Fatalf("ExportCSV failed: %v", err)
	}

	reader := csv.NewReader(&buf)
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("reading exported CSV failed: %v", err)
	}

	// Header + 4 nodes (root, sub, file2.txt, file1.txt)
	if len(records) != 5 {
		t.Fatalf("expected 5 CSV rows (1 header + 4 nodes), got %d", len(records))
	}

	expectedHeader := []string{"Ruta", "Nombre", "Tipo", "Tamano_Bytes", "Tamano_Legible", "Archivos", "Carpetas"}
	for i, h := range expectedHeader {
		if records[0][i] != h {
			t.Errorf("header[%d] = %q, expected %q", i, records[0][i], h)
		}
	}

	// Verify root row
	rootRow := records[1]
	if rootRow[0] != "/test/root" || rootRow[1] != "root" || rootRow[2] != "Directorio" || rootRow[3] != "3000" {
		t.Errorf("unexpected root row: %v", rootRow)
	}

	// Verify nil node error
	if err := ExportCSV(nil, &buf); err == nil {
		t.Error("expected error exporting nil node to CSV")
	}
}

func TestExportFiles(t *testing.T) {
	root := buildTestTree()
	tmpDir := t.TempDir()

	jsonFile := filepath.Join(tmpDir, "reports", "scan.json")
	if err := ExportJSONFile(root, jsonFile); err != nil {
		t.Fatalf("ExportJSONFile failed: %v", err)
	}
	content, err := os.ReadFile(jsonFile)
	if err != nil {
		t.Fatalf("failed to read json file: %v", err)
	}
	if !strings.Contains(string(content), `"name": "root"`) {
		t.Errorf("exported JSON missing expected root name: %s", string(content))
	}

	csvFile := filepath.Join(tmpDir, "reports", "scan.csv")
	if err := ExportCSVFile(root, csvFile); err != nil {
		t.Fatalf("ExportCSVFile failed: %v", err)
	}
	csvContent, err := os.ReadFile(csvFile)
	if err != nil {
		t.Fatalf("failed to read csv file: %v", err)
	}
	if !strings.Contains(string(csvContent), "Tamano_Legible") {
		t.Errorf("exported CSV missing header: %s", string(csvContent))
	}
}
