package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sysdeps", flag.ContinueOnError)
	fs.SetOutput(stderr)
	missingOnly := fs.Bool("missing-only", false, "print only unresolved libraries")
	format := fs.String("format", "text", "output format: text or csv")
	libraryPath := fs.String("library-path", "", "colon-separated extra library directories")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: sysdeps [flags] <binary-or-directory>")
		return 2
	}
	fmtValue := strings.ToLower(*format)
	if fmtValue != "text" && fmtValue != "csv" {
		fmt.Fprintln(stderr, "unsupported format", *format)
		return 2
	}
	opts := Options{
		MissingOnly:  *missingOnly,
		LibraryPaths: splitPaths(*libraryPath),
	}
	deps, err := ReportTree(fs.Arg(0), opts)
	if err != nil {
		fmt.Fprintln(stderr, "scan failed:", err)
		return 1
	}
	var writeErr error
	if fmtValue == "csv" {
		writeErr = WriteCSV(stdout, deps)
	} else {
		writeErr = WriteText(stdout, deps)
	}
	if writeErr != nil {
		fmt.Fprintln(stderr, "write failed:", writeErr)
		return 1
	}
	return 0
}

func splitPaths(value string) []string {
	if value == "" {
		return nil
	}
	var paths []string
	for _, item := range strings.Split(value, string(os.PathListSeparator)) {
		item = strings.TrimSpace(item)
		if item != "" {
			paths = append(paths, item)
		}
	}
	return paths
}
