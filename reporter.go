package main

import (
	"debug/elf"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Dependency struct {
	Binary   string
	Name     string
	Found    bool
	Resolved string
}

type Options struct {
	MissingOnly  bool
	LibraryPaths []string
}

var standardLibraryPaths = []string{
	"/lib",
	"/lib64",
	"/usr/lib",
	"/usr/lib64",
	"/usr/local/lib",
}

func ReportTree(root string, opts Options) ([]Dependency, error) {
	var deps []Dependency
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		needed, err := elfNeeded(path)
		if err != nil || len(needed) == 0 {
			return nil
		}
		binary, err := filepath.Rel(root, path)
		if err != nil || binary == "." {
			binary = filepath.Base(path)
		}
		binary = filepath.ToSlash(binary)
		for _, name := range needed {
			resolved, found := resolveLibrary(name, filepath.Dir(path), opts.LibraryPaths)
			if opts.MissingOnly && found {
				continue
			}
			deps = append(deps, Dependency{
				Binary:   binary,
				Name:     name,
				Found:    found,
				Resolved: resolved,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(deps, func(i, j int) bool {
		if deps[i].Binary != deps[j].Binary {
			return deps[i].Binary < deps[j].Binary
		}
		return deps[i].Name < deps[j].Name
	})
	return deps, nil
}

func elfNeeded(path string) ([]string, error) {
	f, err := elf.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return f.ImportedLibraries()
}

func resolveLibrary(name, binaryDir string, extra []string) (string, bool) {
	if name == "" {
		return "", false
	}
	if filepath.IsAbs(name) {
		if isFile(name) {
			return name, true
		}
		return "", false
	}
	for _, dir := range libraryDirs(binaryDir, extra) {
		candidate := filepath.Join(dir, name)
		if isFile(candidate) {
			return candidate, true
		}
	}
	return "", false
}

func libraryDirs(binaryDir string, extra []string) []string {
	var dirs []string
	seen := make(map[string]bool)
	add := func(dir string) {
		if dir == "" {
			return
		}
		clean := filepath.Clean(dir)
		if seen[clean] {
			return
		}
		seen[clean] = true
		dirs = append(dirs, clean)
	}
	add(binaryDir)
	for _, dir := range extra {
		add(dir)
	}
	for _, dir := range strings.Split(os.Getenv("LD_LIBRARY_PATH"), string(os.PathListSeparator)) {
		add(dir)
	}
	for _, dir := range standardLibraryPaths {
		add(dir)
	}
	return dirs
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
