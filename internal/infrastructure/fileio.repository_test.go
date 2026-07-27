package infrastructure

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
	"github.com/google/go-cmp/cmp"
)

func setupHomeEnv() {
	os.Setenv("HOME", "/tmp/tmuxsessionizer")
}

func TestFileIORepository_ExpandTildeAsHomeDir(t *testing.T) {
	setupHomeEnv()
	t.Parallel()

	fr := &FileIORepository{}

	tests := []struct {
		name    string
		path    string
		want    string
		wantErr error
	}{
		{
			name:    "expand tilde to home directory",
			path:    "~/projects/myproject",
			want:    "/tmp/tmuxsessionizer/projects/myproject",
			wantErr: nil,
		},
		{
			name:    "no tilde, return as is",
			path:    "/var/www/html",
			want:    "/var/www/html",
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()

			got, err := fr.ExpandTildeAsHomeDir(ctx, &params.ExpandTildeAsHomeDirParams{Path: tt.path})
			if !errors.Is(tt.wantErr, err) {
				t.Errorf("ExpandTildeAsHomeDir() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ExpandTildeAsHomeDir() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFileIORepository_Exists_ReturnsNilForExistingDirectory(t *testing.T) {
	t.Parallel()

	fr := &FileIORepository{}
	ctx := t.Context()

	if err := fr.Exists(ctx, &params.ExistsParams{Path: t.TempDir()}); err != nil {
		t.Errorf("expected nil for existing directory, got %v", err)
	}
}

func TestFileIORepository_Exists_ReturnsErrorForMissingPath(t *testing.T) {
	t.Parallel()

	fr := &FileIORepository{}
	ctx := t.Context()

	if err := fr.Exists(ctx, &params.ExistsParams{Path: filepath.Join(t.TempDir(), "missing")}); err == nil {
		t.Error("expected error for missing path, got nil")
	}
}
