package cli

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"
)

var updateSurface = flag.Bool("update", false, "rewrite CLI surface golden files")

func TestSurface(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"schema-agent", []string{"schema", "--agent"}},
		{"help-root", []string{"--help"}},
		{"help-books", []string{"books", "--help"}},
		{"help-doctor", []string{"doctor", "--help"}},
		{"help-download", []string{"download", "--help"}},
		{"help-extract", []string{"extract", "--help"}},
		{"help-info", []string{"info", "--help"}},
		{"help-schema", []string{"schema", "--help"}},
		{"help-search", []string{"search", "--help"}},
		{"help-toc", []string{"toc", "--help"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if err := executeArgs(tt.args, &stdout, &stderr); err != nil {
				t.Fatalf("executeArgs: %v (stderr: %s)", err, &stderr)
			}
			path := filepath.Join("testdata", tt.name+".golden")
			if *updateSurface {
				if err := os.WriteFile(path, stdout.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(stdout.Bytes(), want) {
				t.Errorf("stdout differs from %s\ngot: %q\nwant: %q", path, stdout.Bytes(), want)
			}
		})
	}
}
