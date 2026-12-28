package app

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "test.txt")

	if err := os.WriteFile(filePath, []byte("hello world\n"), 0600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		args    []string
		stdin   string
		isPiped bool
		wantOut string
		wantErr bool
	}{
		{
			name:    "line flag",
			args:    []string{"-l"},
			stdin:   "hello world\n",
			isPiped: true,
			wantOut: "Lines: 1\n",
		},
		{
			name:    "file input",
			args:    []string{filePath},
			wantOut: "==> " + filePath + " <==\nLines: 1\nWords: 2\nBytes: 12\nRunes: 12\n",
		},
		{
			name:    "missing file",
			args:    []string{"missing.txt"},
			wantErr: true,
		},
		{
			name:    "no input",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			application := &App{
				Stdin:  strings.NewReader(tt.stdin),
				Stdout: &stdout,
				Stderr: &stderr,
				IsPiped: func() bool {
					return tt.isPiped
				},
				OpenFile: func(path string) (io.ReadCloser, error) {
					return os.Open(path)
				},
			}

			err := application.Run(tt.args)

			if tt.wantErr && err == nil {
				t.Fatal("expected an error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("Run() error = %v", err)
			}

			if got := stdout.String(); got != tt.wantOut {
				t.Errorf("stdout = %q, want %q", got, tt.wantOut)
			}
		})
	}
}
