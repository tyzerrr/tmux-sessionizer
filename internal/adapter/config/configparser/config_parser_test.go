package configparser

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/adapter/config"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/infrastructure"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// parse returns the immediate subdirectories of each registered entry,
// so the fixture tree mixes directories with a plain file that must be ignored.
func setupProjectTree(t *testing.T, home string) {
	t.Helper()

	for _, dir := range []string{"projects/app", "projects/tool", "personal/blog"} {
		if err := os.MkdirAll(filepath.Join(home, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(home, "projects/README.md"), []byte("readme"), 0o600); err != nil {
		t.Fatal(err)
	}
}

//nolint:paralleltest // t.Setenv keeps HOME scoped to this test, which rules out t.Parallel here and in its subtests.
func Test_ConfigParser_parse(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	setupProjectTree(t, home)

	type result struct {
		Config *config.Config
		Err    error
	}

	tests := []struct {
		name        string
		projectList []string
		want        result
	}{
		{
			name: "including tilde(~) expansion and trailing slash",
			projectList: []string{
				"~/projects/",
			},
			want: result{
				Config: &config.Config{
					Registered: []types.String{
						types.NewString(filepath.Join(home, "projects")),
					},
					Projects: []types.String{
						types.NewString(filepath.Join(home, "projects/app")),
						types.NewString(filepath.Join(home, "projects/tool")),
					},
				},
				Err: nil,
			},
		},
		{
			name: "multiple entries, surrounding blanks and empty entries are normalized",
			projectList: []string{
				" ~/personal ",
				"",
				"~/projects",
			},
			want: result{
				Config: &config.Config{
					Registered: []types.String{
						types.NewString(filepath.Join(home, "personal")),
						types.NewString(filepath.Join(home, "projects")),
					},
					Projects: []types.String{
						types.NewString(filepath.Join(home, "personal/blog")),
						types.NewString(filepath.Join(home, "projects/app")),
						types.NewString(filepath.Join(home, "projects/tool")),
					},
				},
				Err: nil,
			},
		},
		{
			name: "entries whose directory does not exist are kept as registered but yield no projects",
			projectList: []string{
				"~/ghost",
				"~/projects",
			},
			want: result{
				Config: &config.Config{
					Registered: []types.String{
						types.NewString(filepath.Join(home, "ghost")),
						types.NewString(filepath.Join(home, "projects")),
					},
					Projects: []types.String{
						types.NewString(filepath.Join(home, "projects/app")),
						types.NewString(filepath.Join(home, "projects/tool")),
					},
				},
				Err: nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fileIORepository := infrastructure.NewFileIORepository()
			logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
			cp := NewConfigParser(fileIORepository, config.NewEnv(logger, new(map[string]string)))
			cfg, err := cp.parse(context.Background(), tt.projectList)
			got := result{Config: cfg, Err: err}

			opts := []cmp.Option{
				cmp.Comparer(func(a, b types.String) bool {
					return a.Value() == b.Value()
				}),
				cmpopts.EquateErrors(),
			}
			if diff := cmp.Diff(tt.want, got, opts...); diff != "" {
				t.Errorf("ConfigParser.parse() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
