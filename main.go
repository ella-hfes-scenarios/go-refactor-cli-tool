package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	args := os.Args[2:]

	if err := Run(command, args); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

// Run executes the given command with the provided arguments.
// Exported so tests can call it directly.
func Run(command string, args []string) error {
	switch command {

	// ======== LIST ========
	case "list":
		if len(args) < 1 {
			return fmt.Errorf("list requires a directory argument")
		}
		dir := args[0]

		// parse optional --ext flag inline
		var extFilter string
		for _, arg := range args[1:] {
			if strings.HasPrefix(arg, "--ext=") {
				extFilter = strings.TrimPrefix(arg, "--ext=")
			}
		}

		info, err := os.Stat(dir)
		if err != nil {
			return fmt.Errorf("cannot access directory: %v", err)
		}
		if !info.IsDir() {
			return fmt.Errorf("%s is not a directory", dir)
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			return fmt.Errorf("failed to read directory: %v", err)
		}

		var files []string
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if extFilter != "" && filepath.Ext(name) != extFilter {
				continue
			}
			files = append(files, name)
		}

		sort.Strings(files)
		for _, f := range files {
			fmt.Println(f)
		}

	// ======== SEARCH ========
	case "search":
		if len(args) < 2 {
			return fmt.Errorf("search requires a directory and a pattern")
		}
		dir := args[0]
		pattern := args[1]

		info, err := os.Stat(dir)
		if err != nil {
			return fmt.Errorf("cannot access directory: %v", err)
		}
		if !info.IsDir() {
			return fmt.Errorf("%s is not a directory", dir)
		}

		var matches []string
		err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			matched, matchErr := filepath.Match(pattern, d.Name())
			if matchErr != nil {
				return fmt.Errorf("invalid pattern %q: %v", pattern, matchErr)
			}
			if matched {
				relPath, _ := filepath.Rel(dir, path)
				matches = append(matches, relPath)
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("search failed: %v", err)
		}

		sort.Strings(matches)
		for _, m := range matches {
			fmt.Println(m)
		}
		if len(matches) == 0 {
			fmt.Println("no matches found")
		}

	// ======== RENAME ========
	case "rename":
		if len(args) < 2 {
			return fmt.Errorf("rename requires a file path and new name")
		}
		oldPath := args[0]
		newName := args[1]

		info, err := os.Stat(oldPath)
		if err != nil {
			return fmt.Errorf("file not found: %v", err)
		}
		if info.IsDir() {
			return fmt.Errorf("cannot rename a directory, only files")
		}

		if strings.ContainsAny(newName, "/\\") {
			return fmt.Errorf("new name must not contain path separators")
		}

		dir := filepath.Dir(oldPath)
		newPath := filepath.Join(dir, newName)

		if _, err := os.Stat(newPath); err == nil {
			return fmt.Errorf("destination %s already exists", newPath)
		}

		if err := os.Rename(oldPath, newPath); err != nil {
			return fmt.Errorf("rename failed: %v", err)
		}
		fmt.Printf("renamed %s -> %s\n", filepath.Base(oldPath), newName)

	// ======== MOVE ========
	case "move":
		if len(args) < 2 {
			return fmt.Errorf("move requires a source file and destination directory")
		}
		src := args[0]
		destDir := args[1]

		srcInfo, err := os.Stat(src)
		if err != nil {
			return fmt.Errorf("source not found: %v", err)
		}
		if srcInfo.IsDir() {
			return fmt.Errorf("cannot move a directory, only files")
		}

		destInfo, err := os.Stat(destDir)
		if err != nil {
			return fmt.Errorf("destination directory not found: %v", err)
		}
		if !destInfo.IsDir() {
			return fmt.Errorf("%s is not a directory", destDir)
		}

		destPath := filepath.Join(destDir, filepath.Base(src))
		if _, err := os.Stat(destPath); err == nil {
			return fmt.Errorf("file %s already exists in destination", filepath.Base(src))
		}

		if err := os.Rename(src, destPath); err != nil {
			return fmt.Errorf("move failed: %v", err)
		}
		fmt.Printf("moved %s -> %s\n", src, destPath)

	// ======== STATS ========
	case "stats":
		if len(args) < 1 {
			return fmt.Errorf("stats requires a directory argument")
		}
		dir := args[0]

		info, err := os.Stat(dir)
		if err != nil {
			return fmt.Errorf("cannot access directory: %v", err)
		}
		if !info.IsDir() {
			return fmt.Errorf("%s is not a directory", dir)
		}

		var totalFiles int
		var totalSize int64
		extCounts := make(map[string]int)

		err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			totalFiles++
			fi, err := d.Info()
			if err != nil {
				return err
			}
			totalSize += fi.Size()
			ext := filepath.Ext(d.Name())
			if ext == "" {
				ext = "(none)"
			}
			extCounts[ext]++
			return nil
		})
		if err != nil {
			return fmt.Errorf("stats failed: %v", err)
		}

		fmt.Printf("Directory: %s\n", dir)
		fmt.Printf("Total files: %d\n", totalFiles)
		fmt.Printf("Total size: %d bytes\n", totalSize)
		fmt.Println("File types:")

		// Sort extensions for deterministic output
		exts := make([]string, 0, len(extCounts))
		for ext := range extCounts {
			exts = append(exts, ext)
		}
		sort.Strings(exts)
		for _, ext := range exts {
			fmt.Printf("  %s: %d\n", ext, extCounts[ext])
		}

	// ======== CLEANUP ========
	case "cleanup":
		if len(args) < 1 {
			return fmt.Errorf("cleanup requires a directory argument")
		}
		dir := args[0]

		dryRun := false
		for _, arg := range args[1:] {
			if arg == "--dry-run" {
				dryRun = true
			}
		}

		info, err := os.Stat(dir)
		if err != nil {
			return fmt.Errorf("cannot access directory: %v", err)
		}
		if !info.IsDir() {
			return fmt.Errorf("%s is not a directory", dir)
		}

		tempExts := map[string]bool{
			".tmp": true, ".bak": true, ".swp": true, ".swo": true,
			".log": true, "~": true,
		}

		var removedFiles []string
		var removedDirs []string

		// First pass: remove temp files
		err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			ext := filepath.Ext(d.Name())
			isTilde := strings.HasSuffix(d.Name(), "~")
			if tempExts[ext] || isTilde {
				if dryRun {
					fmt.Printf("[dry-run] would remove: %s\n", path)
				} else {
					if err := os.Remove(path); err != nil {
						return fmt.Errorf("failed to remove %s: %v", path, err)
					}
				}
				removedFiles = append(removedFiles, path)
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("cleanup failed during file removal: %v", err)
		}

		// Second pass: remove empty directories (bottom-up)
		var emptyDirs []string
		filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || !d.IsDir() || path == dir {
				return nil
			}
			entries, err := os.ReadDir(path)
			if err != nil {
				return nil
			}
			if len(entries) == 0 {
				emptyDirs = append(emptyDirs, path)
			}
			return nil
		})

		// Remove in reverse order (deepest first)
		for i := len(emptyDirs) - 1; i >= 0; i-- {
			path := emptyDirs[i]
			if dryRun {
				fmt.Printf("[dry-run] would remove empty dir: %s\n", path)
			} else {
				if err := os.Remove(path); err == nil {
					removedDirs = append(removedDirs, path)
				}
			}
		}

		action := "removed"
		if dryRun {
			action = "would remove"
		}
		fmt.Printf("%s %d files, %d empty directories\n", action, len(removedFiles), len(removedDirs))

	default:
		return fmt.Errorf("unknown command: %s", command)
	}

	return nil
}

func printUsage() {
	fmt.Println(`filetool - A file management CLI tool

Usage: filetool <command> [arguments]

Commands:
  list    <dir> [--ext=.go]     List files in directory
  search  <dir> <pattern>       Search for files matching pattern
  rename  <path> <new-name>     Rename a file
  move    <src> <dest-dir>      Move a file to another directory
  stats   <dir>                 Show file statistics
  cleanup <dir> [--dry-run]     Remove temp files and empty dirs`)
}
