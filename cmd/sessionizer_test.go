package cmd

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/tyzerrr/tmux-sessionizer/internal/adapter/config"
	"github.com/tyzerrr/tmux-sessionizer/internal/adapter/config/configparser"
	"github.com/tyzerrr/tmux-sessionizer/internal/domain"
	"github.com/tyzerrr/tmux-sessionizer/internal/infrastructure"
	"github.com/tyzerrr/tmux-sessionizer/internal/infrastructure/di"
	"github.com/tyzerrr/tmux-sessionizer/internal/types"
	interfaces "github.com/tyzerrr/tmux-sessionizer/internal/usecase/interface"
	"github.com/tyzerrr/tmux-sessionizer/internal/usecase/params"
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

// runTestCmd drives the real command tree with a test container and returns what it printed.
func runTestCmd(t *testing.T, container interfaces.Container, args ...string) (string, error) {
	t.Helper()

	cmd := newCmd("test-version", func(context.Context) (interfaces.Container, error) { return container, nil })
	out := &bytes.Buffer{}
	cmd.Writer = out
	cmd.ErrWriter = io.Discard

	cmdRunMu.Lock()
	defer cmdRunMu.Unlock()
	err := cmd.Run(t.Context(), append([]string{"tmux-sessionizer"}, args...))
	return out.String(), err
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()

	configFileAbs := filepath.Join(t.TempDir(), ".tmux-sessionizer")
	if err := os.WriteFile(configFileAbs, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return configFileAbs
}

func TestCmd_InvalidCommand_ReturnsErrNoSuchCmd(t *testing.T) {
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
			name: "list with extra argument",
			args: []string{"list", "unexpected"},
		},
		{
			name: "delete with extra argument",
			args: []string{"delete", "all"},
		},
		{
			name: "rename with extra argument",
			args: []string{"rename", "extra"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := runTestCmd(t, newTestContainer(t), tt.args...)

			if diff := cmp.Diff(ErrNoSuchCmd, err, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("cmd.Run(%q) error mismatch (-want +got):\n%s", tt.args, diff)
			}
		})
	}
}

func TestCmd_Version(t *testing.T) {
	t.Parallel()

	type result struct {
		Out string
		Err error
	}

	tests := []struct {
		name string
		args []string
		want result
	}{
		{
			name: "version flag",
			args: []string{"--version"},
			want: result{Out: "tmux-sessionizer version test-version\n", Err: nil},
		},
		{
			name: "short version flag",
			args: []string{"-v"},
			want: result{Out: "tmux-sessionizer version test-version\n", Err: nil},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			out, err := runTestCmd(t, newTestContainer(t), tt.args...)
			got := result{Out: out, Err: err}

			if diff := cmp.Diff(tt.want, got, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("cmd.Run(%q) mismatch (-want +got):\n%s", tt.args, diff)
			}
		})
	}
}

func TestCmd_Help_ReturnsNil(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "help subcommand",
			args: []string{"help"},
		},
		{
			name: "help flag",
			args: []string{"--help"},
		},
		{
			name: "help flag on subcommand",
			args: []string{"rename", "--help"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := runTestCmd(t, newTestContainer(t), tt.args...)

			if diff := cmp.Diff(nil, err, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("cmd.Run(%q) error mismatch (-want +got):\n%s", tt.args, diff)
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
