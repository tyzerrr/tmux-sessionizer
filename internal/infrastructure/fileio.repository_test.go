package infrastructure

import (
	"path/filepath"
	"testing"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

//nolint:paralleltest // t.Setenv keeps HOME scoped to this test, which rules out t.Parallel here and in its subtests.
func TestFileIORepository_ExpandTildeAsHomeDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	fr := &FileIORepository{}

	type result struct {
		Path string
		Err  error
	}

	tests := []struct {
		name string
		path string
		want result
	}{
		{
			name: "expand tilde to home directory",
			path: "~/projects/myproject",
			want: result{Path: filepath.Join(home, "projects/myproject"), Err: nil},
		},
		{
			name: "no tilde, return as is",
			path: "/var/www/html",
			want: result{Path: "/var/www/html", Err: nil},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()

			path, err := fr.ExpandTildeAsHomeDir(ctx, &params.ExpandTildeAsHomeDirParams{Path: tt.path})
			got := result{Path: path, Err: err}

			if diff := cmp.Diff(tt.want, got, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("ExpandTildeAsHomeDir() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFileIORepository_Exists(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		relPath string
		wantErr error
	}{
		{
			name:    "Return nil for existing directory",
			relPath: "",
			wantErr: nil,
		},
		{
			name:    "Return error for missing path",
			relPath: "missing",
			wantErr: cmpopts.AnyError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fr := &FileIORepository{}

			err := fr.Exists(t.Context(), &params.ExistsParams{Path: filepath.Join(t.TempDir(), tt.relPath)})

			if diff := cmp.Diff(tt.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("Exists() error mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
