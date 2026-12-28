package input

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpen(t *testing.T) {
	dir := t.TempDir()

	filePath := filepath.Join(dir, "test.txt")

	if err := os.WriteFile(filePath, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{
			name:    "existing file",
			path:    filePath,
			wantErr: false,
		},
		{
			name:    "missing file",
			path:    filepath.Join(dir, "missing.txt"),
			wantErr: true,
		},
		{
			name:    "directory",
			path:    dir,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := Open(tt.path)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Open() err = %v", err)
			}

			if err := file.Close(); err != nil {
				t.Fatalf("Close() error = %v", err)
			}
		})
	}
}
