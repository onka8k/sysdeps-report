package main

import (
	"encoding/csv"
	"fmt"
	"io"
)

func WriteCSV(w io.Writer, deps []Dependency) error {
	writer := csv.NewWriter(w)
	if err := writer.Write([]string{"binary", "library", "status", "resolved"}); err != nil {
		return err
	}
	for _, dep := range deps {
		status := "found"
		if !dep.Found {
			status = "missing"
		}
		if err := writer.Write([]string{dep.Binary, dep.Name, status, dep.Resolved}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func WriteText(w io.Writer, deps []Dependency) error {
	for _, dep := range deps {
		status := "found"
		if !dep.Found {
			status = "missing"
		}
		var err error
		if dep.Resolved != "" {
			_, err = fmt.Fprintln(w, dep.Binary, dep.Name, status, dep.Resolved)
		} else {
			_, err = fmt.Fprintln(w, dep.Binary, dep.Name, status)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
