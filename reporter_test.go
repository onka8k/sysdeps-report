package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveLibraryUsesExtraPath(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "libdemo.so")
	if err := os.WriteFile(lib, []byte("not really elf"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, ok := resolveLibrary("libdemo.so", t.TempDir(), []string{dir})
	if !ok {
		t.Fatal("expected library to resolve")
	}
	if got != lib {
		t.Fatalf("got %q want %q", got, lib)
	}
}

func TestResolveLibraryReportsMissing(t *testing.T) {
	if got, ok := resolveLibrary("libabsent.so", t.TempDir(), nil); ok {
		t.Fatalf("unexpected resolution %q", got)
	}
}

func TestWriteCSV(t *testing.T) {
	deps := []Dependency{
		{Binary: "bin/app", Name: "libc.so.6", Found: true, Resolved: "/lib/libc.so.6"},
		{Binary: "bin/app", Name: "libmissing.so", Found: false},
	}
	var buf bytes.Buffer
	if err := WriteCSV(&buf, deps); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{
		"binary,library,status,resolved",
		"bin/app,libc.so.6,found,/lib/libc.so.6",
		"bin/app,libmissing.so,missing,",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("csv missing %q in %q", want, out)
		}
	}
}

func TestRunRejectsUnknownFormat(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"-format", "xml", "."}, &out, &errOut)
	if code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "unsupported format") {
		t.Fatalf("stderr = %q", errOut.String())
	}
}

func TestRunEmptyDirectory(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{t.TempDir()}, &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %s", code, errOut.String())
	}
	if out.Len() != 0 {
		t.Fatalf("unexpected output %q", out.String())
	}
}
