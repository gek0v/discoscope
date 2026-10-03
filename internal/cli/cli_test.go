package cli

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"discoscope/internal/scanner"
)

func TestCLIFlagsHelp(t *testing.T) {
	// Calling Run with -h should return flag.ErrHelp
	err := Run([]string{"-h"})
	if err == nil || !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("expected flag.ErrHelp when -h is passed, got: %v", err)
	}
}

func TestCLIBadFlag(t *testing.T) {
	err := Run([]string{"--invalid-flag-12345"})
	if err == nil {
		t.Fatal("expected error on unknown flag")
	}
}

func createTestTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	subDir := filepath.Join(dir, "sub")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(subDir, "hello.txt"), []byte("Hello DiscoScope Headless!"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "binary.dat"), make([]byte, 512), 0644); err != nil {
		t.Fatal(err)
	}

	return dir
}

func TestHeadlessExportJSON(t *testing.T) {
	dir := createTestTree(t)
	outJSON := filepath.Join(t.TempDir(), "export.json")

	args := []string{
		"--path", dir,
		"--export-json", outJSON,
		"--headless",
	}

	if err := Run(args); err != nil {
		t.Fatalf("Run() returned unexpected error: %v", err)
	}

	data, err := os.ReadFile(outJSON)
	if err != nil {
		t.Fatalf("failed to read exported JSON file: %v", err)
	}

	var root scanner.NodeDTO
	if err := json.Unmarshal(data, &root); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if !root.IsDir {
		t.Errorf("expected root to be a directory, got is_dir=false")
	}
	if root.FileCount != 2 {
		t.Errorf("expected FileCount 2, got %d", root.FileCount)
	}
	if root.DirCount != 1 {
		t.Errorf("expected DirCount 1, got %d", root.DirCount)
	}
	expectedSize := int64(len("Hello DiscoScope Headless!") + 512)
	if root.Size != expectedSize {
		t.Errorf("expected Size %d, got %d", expectedSize, root.Size)
	}
	if len(root.Children) != 2 {
		t.Fatalf("expected 2 direct children under root, got %d", len(root.Children))
	}
}

func TestHeadlessExportCSV(t *testing.T) {
	dir := createTestTree(t)
	outCSV := filepath.Join(t.TempDir(), "export.csv")

	args := []string{
		"--path", dir,
		"--export-csv", outCSV,
		"--headless",
	}

	if err := Run(args); err != nil {
		t.Fatalf("Run() returned unexpected error: %v", err)
	}

	f, err := os.Open(outCSV)
	if err != nil {
		t.Fatalf("failed to open exported CSV file: %v", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("failed to parse CSV: %v", err)
	}

	if len(rows) < 4 {
		t.Fatalf("expected at least 4 rows in CSV (header + root + sub + 2 files), got %d", len(rows))
	}

	expectedHeader := []string{"Ruta", "Nombre", "Tipo", "Tamano_Bytes", "Tamano_Legible", "Archivos", "Carpetas"}
	for i, col := range expectedHeader {
		if rows[0][i] != col {
			t.Errorf("expected header column %d to be %q, got %q", i, col, rows[0][i])
		}
	}

	// Verify root row is present and is marked as Directorio
	foundRoot := false
	foundFile := false
	for _, row := range rows[1:] {
		if row[2] == "Directorio" && strings.HasSuffix(row[0], filepath.Base(dir)) {
			foundRoot = true
		}
		if row[2] == "Archivo" && row[1] == "hello.txt" {
			foundFile = true
			if row[5] != "1" { // FileCount for file node
				t.Errorf("expected FileCount 1 for hello.txt, got %s", row[5])
			}
		}
	}

	if !foundRoot {
		t.Error("expected to find root directory row in CSV")
	}
	if !foundFile {
		t.Error("expected to find hello.txt file row in CSV")
	}
}

func TestHeadlessExportBoth(t *testing.T) {
	dir := createTestTree(t)
	tmp := t.TempDir()
	outJSON := filepath.Join(tmp, "out.json")
	outCSV := filepath.Join(tmp, "out.csv")

	args := []string{
		"--path", dir,
		"--export-json", outJSON,
		"--export-csv", outCSV,
		"--headless",
	}

	if err := Run(args); err != nil {
		t.Fatalf("Run() with both export flags returned error: %v", err)
	}

	if _, err := os.Stat(outJSON); err != nil {
		t.Fatalf("expected JSON file to exist: %v", err)
	}
	if _, err := os.Stat(outCSV); err != nil {
		t.Fatalf("expected CSV file to exist: %v", err)
	}
}

func TestHeadlessWithoutExports(t *testing.T) {
	dir := createTestTree(t)

	args := []string{
		"--path", dir,
		"--headless",
	}

	if err := Run(args); err != nil {
		t.Fatalf("Run() headless without export flags failed: %v", err)
	}
}

func TestHeadlessInvalidPath(t *testing.T) {
	invalidPath := filepath.Join(t.TempDir(), "non_existent_dir_12345")

	args := []string{
		"--path", invalidPath,
		"--headless",
	}

	err := Run(args)
	if err == nil {
		t.Fatal("expected error when scanning non-existent path in headless mode, got nil")
	}
}
