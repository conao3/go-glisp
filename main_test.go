package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCLI(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "script.lisp")
	if err := os.WriteFile(input, []byte("(cons 6 7)"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name             string
		args             []string
		out, diagnostics string
		status           int
	}{
		{"default", nil, "(1 . 2)\n", "", 0},
		{"explicit stdin", []string{"-i", "-", "-se"}, "(1 . 2)\n", "", 0},
		{"reader", []string{"-sr", "-se"}, "(cons 1 2)\n", "", 0},
		{"script file", []string{"-i", input}, "(6 . 7)\n", "", 0},
		{"missing file", []string{"-i", filepath.Join(dir, "missing.lisp")}, "", "missing.lisp", 1},
		{"help", []string{"-h"}, "", "Usage of go-glisp", 0},
		{"unknown flag", []string{"-invalid"}, "", "flag provided but not defined", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, diagnostics bytes.Buffer
			status := run(tc.args, strings.NewReader("(cons 1 2)"), &out, &diagnostics, false)
			if status != tc.status || out.String() != tc.out ||
				(tc.diagnostics == "" && diagnostics.Len() != 0) ||
				!strings.Contains(diagnostics.String(), tc.diagnostics) {
				t.Fatalf("status = %d, out = %q, diagnostics = %q", status, &out, &diagnostics)
			}
		})
	}
}

func TestBatchEvaluationFailure(t *testing.T) {
	var out, diagnostics bytes.Buffer
	status := run(nil, strings.NewReader("(car 1)"), &out, &diagnostics, false)
	if status != 1 || out.Len() != 0 || !strings.Contains(diagnostics.String(), "car expects") {
		t.Fatalf("status = %d, out = %q, diagnostics = %q", status, &out, &diagnostics)
	}
}
