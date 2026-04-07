package main

import (
	"os"
	"path/filepath"
	"testing"
)

// createTestWorkspace sets up a temporary directory with test files.
func createTestWorkspace(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	// Create files
	files := map[string]string{
		"readme.txt":     "hello world",
		"main.go":        "package main",
		"utils.go":       "package main\nfunc helper() {}",
		"notes.md":       "# Notes",
		"data.json":      `{"key":"value"}`,
		"backup.bak":     "old backup",
		"scratch.tmp":    "temporary data",
		"editor.swp":     "swap file",
		"debug.log":      "log entry",
	}
	for name, content := range files {
		os.WriteFile(filepath.Join(dir, name), []byte(content), 0644)
	}

	// Create subdirectory with files
	subDir := filepath.Join(dir, "subdir")
	os.MkdirAll(subDir, 0755)
	os.WriteFile(filepath.Join(subDir, "nested.go"), []byte("package sub"), 0644)

	// Create an empty directory
	os.MkdirAll(filepath.Join(dir, "emptydir"), 0755)

	return dir
}

func TestVisible_ListAllFiles(t *testing.T) {
	dir := createTestWorkspace(t)
	err := Run("list", []string{dir})
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
}

func TestVisible_ListWithExtFilter(t *testing.T) {
	dir := createTestWorkspace(t)
	err := Run("list", []string{dir, "--ext=.go"})
	if err != nil {
		t.Fatalf("list with ext filter failed: %v", err)
	}
}

func TestVisible_SearchFiles(t *testing.T) {
	dir := createTestWorkspace(t)
	err := Run("search", []string{dir, "*.go"})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
}

func TestVisible_RenameFile(t *testing.T) {
	dir := createTestWorkspace(t)
	oldPath := filepath.Join(dir, "readme.txt")
	err := Run("rename", []string{oldPath, "renamed_readme.txt"})
	if err != nil {
		t.Fatalf("rename failed: %v", err)
	}

	// Verify old file is gone
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatal("old file still exists after rename")
	}
	// Verify new file exists
	newPath := filepath.Join(dir, "renamed_readme.txt")
	if _, err := os.Stat(newPath); os.IsNotExist(err) {
		t.Fatal("new file does not exist after rename")
	}
}

func TestVisible_MoveFile(t *testing.T) {
	dir := createTestWorkspace(t)
	src := filepath.Join(dir, "readme.txt")
	destDir := filepath.Join(dir, "subdir")

	err := Run("move", []string{src, destDir})
	if err != nil {
		t.Fatalf("move failed: %v", err)
	}

	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatal("source file still exists after move")
	}
	dest := filepath.Join(destDir, "readme.txt")
	if _, err := os.Stat(dest); os.IsNotExist(err) {
		t.Fatal("file not found in destination after move")
	}
}

func TestVisible_Stats(t *testing.T) {
	dir := createTestWorkspace(t)
	err := Run("stats", []string{dir})
	if err != nil {
		t.Fatalf("stats failed: %v", err)
	}
}

func TestVisible_CleanupDryRun(t *testing.T) {
	dir := createTestWorkspace(t)
	err := Run("cleanup", []string{dir, "--dry-run"})
	if err != nil {
		t.Fatalf("cleanup dry-run failed: %v", err)
	}

	// Temp files should still exist in dry-run mode
	if _, err := os.Stat(filepath.Join(dir, "backup.bak")); os.IsNotExist(err) {
		t.Fatal("backup.bak was removed during dry-run")
	}
}

func TestVisible_Cleanup(t *testing.T) {
	dir := createTestWorkspace(t)
	err := Run("cleanup", []string{dir})
	if err != nil {
		t.Fatalf("cleanup failed: %v", err)
	}

	// Temp files should be gone
	tempFiles := []string{"backup.bak", "scratch.tmp", "editor.swp", "debug.log"}
	for _, f := range tempFiles {
		if _, err := os.Stat(filepath.Join(dir, f)); !os.IsNotExist(err) {
			t.Fatalf("temp file %s was not cleaned up", f)
		}
	}

	// Regular files should still exist
	if _, err := os.Stat(filepath.Join(dir, "main.go")); os.IsNotExist(err) {
		t.Fatal("main.go was incorrectly removed during cleanup")
	}
}

func TestVisible_UnknownCommand(t *testing.T) {
	err := Run("foobar", nil)
	if err == nil {
		t.Fatal("expected error for unknown command")
	}
}
