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
	"github.com/urfave/cli/v3"
)

// urfave/cli/v3 mutates package-level state (HelpFlag etc.) inside
// Command.Run, so concurrent Runs from parallel tests trip the race
// detector even though each test builds its own Command.
//
//nolint:gochecknoglobals // must be shared across parallel tests to serialize Run.
var cmdRunMu sync.Mutex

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

func TestRunWithHandler_InvalidCommand_ReturnsErrNoSuchCmd(t *testing.T) {
	t.Parallel()

	err := runTestCmd(t, newTestContainer(t), "invalid")

	if !errors.Is(err, ErrNoSuchCmd) {
		t.Errorf("expected ErrNoSuchCmd, got %v", err)
	}
}

func TestLoadExistingSessions_ReturnsDiscoveredSessions(t *testing.T) {
	t.Parallel()

	want := map[types.String]*domain.Session{
		types.NewString("/project"): domain.NewSession(types.NewString("project"), types.NewString("/project")),
	}
	called := false

	got := loadExistingSessions(t.Context(), func(_ context.Context, _ *params.FindExistingSessionsParams) (map[types.String]*domain.Session, error) {
		called = true
		return want, nil
	})

	if !called {
		t.Fatal("FindExistingSessions() was not called")
	}
	if got[types.NewString("/project")] != want[types.NewString("/project")] {
		t.Error("loadExistingSessions() did not return the discovered session")
	}
}

func TestLoadExistingSessions_OnDiscoveryErrorReturnsEmptyMap(t *testing.T) {
	t.Parallel()

	got := loadExistingSessions(t.Context(), func(_ context.Context, _ *params.FindExistingSessionsParams) (map[types.String]*domain.Session, error) {
		return nil, errors.New("tmux is not running")
	})

	if len(got) != 0 {
		t.Errorf("loadExistingSessions() returned %d sessions, want 0", len(got))
	}
}

func TestLoadConfig_WithInvalidPrefixDoesNotReadConfig(t *testing.T) {
	t.Parallel()

	configFileAbs := filepath.Join(t.TempDir(), ".tmux-sessionizer")
	if err := os.WriteFile(configFileAbs, []byte("invalid=/project"), 0o600); err != nil {
		t.Fatal(err)
	}
	called := false

	_, err := loadConfig(t.Context(), configFileAbs, func(context.Context) (*config.Config, error) {
		called = true
		return config.NewConfig(), nil
	})

	if err == nil {
		t.Fatal("loadConfig() error = nil, want validation error")
	}
	if called {
		t.Error("config reader was called for an invalid config")
	}
}

func TestLoadConfig_WithValidPrefixReadsConfig(t *testing.T) {
	t.Parallel()

	configFileAbs := filepath.Join(t.TempDir(), ".tmux-sessionizer")
	if err := os.WriteFile(configFileAbs, []byte(configparser.ConfigPrefix), 0o600); err != nil {
		t.Fatal(err)
	}
	want := config.NewConfig()

	got, err := loadConfig(t.Context(), configFileAbs, func(context.Context) (*config.Config, error) {
		return want, nil
	})
	if err != nil {
		t.Fatalf("loadConfig() failed: %v", err)
	}
	if got != want {
		t.Error("loadConfig() did not return the parsed config")
	}
}
