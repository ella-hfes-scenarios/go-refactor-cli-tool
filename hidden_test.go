package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// --- Additional functional tests ---

func TestHidden_ListNonexistentDir(t *testing.T) {
	err := Run("list", []string{"/tmp/nonexistent_dir_abc123"})
	if err == nil {
		t.Fatal("expected error for nonexistent directory")
	}
}

func TestHidden_ListNotADirectory(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "afile.txt")
	os.WriteFile(f, []byte("hi"), 0644)
	err := Run("list", []string{f})
	if err == nil {
		t.Fatal("expected error when listing a file, not a directory")
	}
}

func TestHidden_SearchNoMatches(t *testing.T) {
	dir := createTestWorkspace(t)
	err := Run("search", []string{dir, "*.xyz"})
	if err != nil {
		t.Fatalf("search should succeed even with no matches: %v", err)
	}
}

func TestHidden_RenameNonexistentFile(t *testing.T) {
	err := Run("rename", []string{"/tmp/no_such_file_abc123.txt", "newname.txt"})
	if err == nil {
		t.Fatal("expected error renaming nonexistent file")
	}
}

func TestHidden_RenameWithPathSeparator(t *testing.T) {
	dir := createTestWorkspace(t)
	src := filepath.Join(dir, "readme.txt")
	err := Run("rename", []string{src, "sub/name.txt"})
	if err == nil {
		t.Fatal("expected error when new name contains path separator")
	}
}

func TestHidden_RenameToExistingFile(t *testing.T) {
	dir := createTestWorkspace(t)
	src := filepath.Join(dir, "readme.txt")
	err := Run("rename", []string{src, "main.go"})
	if err == nil {
		t.Fatal("expected error when destination already exists")
	}
}

func TestHidden_MoveToNonDir(t *testing.T) {
	dir := createTestWorkspace(t)
	src := filepath.Join(dir, "readme.txt")
	dest := filepath.Join(dir, "main.go")
	err := Run("move", []string{src, dest})
	if err == nil {
		t.Fatal("expected error when dest is not a directory")
	}
}

func TestHidden_MoveAlreadyExists(t *testing.T) {
	dir := createTestWorkspace(t)
	// Create a file in subdir with same name
	os.WriteFile(filepath.Join(dir, "subdir", "readme.txt"), []byte("exists"), 0644)
	src := filepath.Join(dir, "readme.txt")
	err := Run("move", []string{src, filepath.Join(dir, "subdir")})
	if err == nil {
		t.Fatal("expected error when file already exists in destination")
	}
}

func TestHidden_StatsMissingArgs(t *testing.T) {
	err := Run("stats", nil)
	if err == nil {
		t.Fatal("expected error for missing args")
	}
}

func TestHidden_ListMissingArgs(t *testing.T) {
	err := Run("list", nil)
	if err == nil {
		t.Fatal("expected error for missing args")
	}
}

func TestHidden_SearchMissingArgs(t *testing.T) {
	err := Run("search", []string{"."})
	if err == nil {
		t.Fatal("expected error for missing pattern arg")
	}
}

func TestHidden_RenameMissingArgs(t *testing.T) {
	err := Run("rename", []string{"onlyone"})
	if err == nil {
		t.Fatal("expected error for missing new name arg")
	}
}

func TestHidden_MoveMissingArgs(t *testing.T) {
	err := Run("move", []string{"onlyone"})
	if err == nil {
		t.Fatal("expected error for missing dest arg")
	}
}

func TestHidden_CleanupRemovesEmptyDirs(t *testing.T) {
	dir := createTestWorkspace(t)
	err := Run("cleanup", []string{dir})
	if err != nil {
		t.Fatalf("cleanup failed: %v", err)
	}
	// emptydir should be removed
	if _, err := os.Stat(filepath.Join(dir, "emptydir")); !os.IsNotExist(err) {
		t.Fatal("emptydir should have been removed during cleanup")
	}
}

// --- Structural checks ---

func TestHidden_Structure_CommandsDirectoryExists(t *testing.T) {
	if _, err := os.Stat("commands"); os.IsNotExist(err) {
		t.Fatal("commands/ directory does not exist — refactoring required")
	}
}

func TestHidden_Structure_CommandInterfaceFileExists(t *testing.T) {
	if _, err := os.Stat(filepath.Join("commands", "command.go")); os.IsNotExist(err) {
		t.Fatal("commands/command.go (Command interface) does not exist")
	}
}

func TestHidden_Structure_SeparateCommandFiles(t *testing.T) {
	expectedFiles := []string{"list.go", "search.go", "rename.go", "move.go", "stats.go", "cleanup.go"}
	for _, f := range expectedFiles {
		path := filepath.Join("commands", f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("commands/%s does not exist", f)
		}
	}
}

func TestHidden_Structure_ErrorsPackageExists(t *testing.T) {
	if _, err := os.Stat(filepath.Join("errors", "errors.go")); os.IsNotExist(err) {
		t.Fatal("errors/errors.go does not exist — custom error types required")
	}
}

func TestHidden_Structure_NoGiantSwitchInMain(t *testing.T) {
	data, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatalf("failed to read main.go: %v", err)
	}
	content := string(data)
	// Count case statements — after refactoring, main.go should not have many
	caseCount := strings.Count(content, "case \"")
	if caseCount > 2 {
		t.Errorf("main.go still contains %d case clauses (expected <= 2 after refactoring — use command registry)", caseCount)
	}
}

func TestHidden_Structure_CommandRunMethodsUnder60Lines(t *testing.T) {
	cmdDir := "commands"
	if _, err := os.Stat(cmdDir); os.IsNotExist(err) {
		t.Skip("commands/ directory does not exist yet")
	}

	fset := token.NewFileSet()
	entries, err := os.ReadDir(cmdDir)
	if err != nil {
		t.Fatalf("failed to read commands directory: %v", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		if strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path := filepath.Join(cmdDir, entry.Name())
		node, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("failed to parse %s: %v", path, err)
		}

		for _, decl := range node.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name.Name != "Run" {
				continue
			}
			start := fset.Position(fn.Body.Lbrace)
			end := fset.Position(fn.Body.Rbrace)
			lines := end.Line - start.Line
			if lines > 60 {
				t.Errorf("Run() in %s is %d lines (max 60)", path, lines)
			}
		}
	}
}

func TestHidden_Structure_ProperErrorWrapping(t *testing.T) {
	cmdDir := "commands"
	if _, err := os.Stat(cmdDir); os.IsNotExist(err) {
		t.Skip("commands/ directory does not exist yet")
	}

	entries, err := os.ReadDir(cmdDir)
	if err != nil {
		t.Fatalf("failed to read commands directory: %v", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		if entry.Name() == "command.go" {
			continue
		}
		path := filepath.Join(cmdDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("failed to read %s: %v", path, err)
		}
		content := string(data)
		// Check that errors use %w wrapping
		if strings.Contains(content, "fmt.Errorf") && !strings.Contains(content, "%w") {
			t.Errorf("%s uses fmt.Errorf without %%w error wrapping", entry.Name())
		}
	}
}
