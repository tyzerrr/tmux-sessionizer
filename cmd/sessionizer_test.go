package cmd

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/adapter/config"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/adapter/config/configparser"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/domain"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/infrastructure"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/infrastructure/di"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/types"
	interfaces "github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/interface"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/urfave/cli/v3"
)

// urfave/cli/v3 mutates package-level state (HelpFlag etc.) inside
// Command.Run, so concurrent Runs from parallel tests trip the race
// detector even though each test builds its own Command.
//
//nolint:gochecknoglobals // must be shared across parallel tests to serialize Run.
var cmdRunMu sync.Mutex

// types.String hides its value in an unexported field, so cmp can't compare it structurally.
//
//nolint:gochecknoglobals // shared, immutable cmp option.
var cmpTypesString = cmp.Comparer(func(a, b types.String) bool { return a.Value() == b.Value() })

func newTestContainer(t *testing.T) interfaces.Container {
	t.Helper()

	logger := slog.New(slog.DiscardHandler)
	env := config.NewEnv(logger, new(map[string]string))
	sessions := make(map[types.String]*domain.Session)
	transformer := domain.NewTransformer()

	return di.NewContainer(
		env,
		config.NewConfig(),
		infrastructure.NewSessionRepository(sessions, transformer),
		infrastructure.NewTmuxRepository(),
		infrastructure.NewFileIORepository(),
	)
}

// runTestCmd drives runWithHandler through a real cli.Command.
func runTestCmd(t *testing.T, container interfaces.Container, args ...string) error {
	t.Helper()

	cmd := &cli.Command{
		Name:  "mock tmux-sessionizer",
		Usage: "mock tmux session manager",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return runWithHandler(ctx, cmd, container)
		},
	}

	cmdRunMu.Lock()
	defer cmdRunMu.Unlock()
	return cmd.Run(t.Context(), append([]string{"tmux-sessionizer"}, args...))
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()

	configFileAbs := filepath.Join(t.TempDir(), ".tmux-sessionizer")
	if err := os.WriteFile(configFileAbs, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return configFileAbs
}

func TestRunWithHandler_InvalidCommand_ReturnsErrNoSuchCmd(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "Unknown subcommand",
			args: []string{"invalid"},
		},
		{
			name: "rename with extra argument",
			args: []string{"rename", "extra"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := runTestCmd(t, newTestContainer(t), tt.args...)

			if diff := cmp.Diff(ErrNoSuchCmd, err, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("runWithHandler(%q) error mismatch (-want +got):\n%s", tt.args, diff)
			}
		})
	}
}

func TestLoadExistingSessions(t *testing.T) {
	t.Parallel()

	type result struct {
		Called   bool
		Sessions map[types.String]*domain.Session
	}

	tests := []struct {
		name          string
		foundSessions map[types.String]*domain.Session
		findErr       error
		want          result
	}{
		{
			name: "Return discovered sessions",
			foundSessions: map[types.String]*domain.Session{
				types.NewString("/project"): domain.NewSession(types.NewString("project"), types.NewString("/project")),
			},
			findErr: nil,
			want: result{
				Called: true,
				Sessions: map[types.String]*domain.Session{
					types.NewString("/project"): domain.NewSession(types.NewString("project"), types.NewString("/project")),
				},
			},
		},
		{
			name:          "Return empty map on discovery error",
			foundSessions: nil,
			findErr:       errors.New("tmux is not running"),
			want: result{
				Called:   true,
				Sessions: map[types.String]*domain.Session{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			called := false
			sessions := loadExistingSessions(t.Context(), func(_ context.Context, _ *params.FindExistingSessionsParams) (map[types.String]*domain.Session, error) {
				called = true
				return tt.foundSessions, tt.findErr
			})
			got := result{Called: called, Sessions: sessions}

			if diff := cmp.Diff(tt.want, got, cmpTypesString); diff != "" {
				t.Errorf("loadExistingSessions() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestLoadConfig(t *testing.T) {
	t.Parallel()

	type result struct {
		ReaderCalled bool
		Config       *config.Config
		Err          error
	}

	tests := []struct {
		name    string
		content string
		want    result
	}{
		{
			name:    "Read config when prefix is valid",
			content: configparser.ConfigPrefix,
			want:    result{ReaderCalled: true, Config: config.NewConfig(), Err: nil},
		},
		{
			name:    "Do not read config when prefix is invalid",
			content: "invalid=/project",
			want:    result{ReaderCalled: false, Config: nil, Err: cmpopts.AnyError},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			configFileAbs := writeConfig(t, tt.content)
			called := false

			cfg, err := loadConfig(t.Context(), configFileAbs, func(context.Context) (*config.Config, error) {
				called = true
				return config.NewConfig(), nil
			})
			got := result{ReaderCalled: called, Config: cfg, Err: err}

			if diff := cmp.Diff(tt.want, got, cmpTypesString, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("loadConfig() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
