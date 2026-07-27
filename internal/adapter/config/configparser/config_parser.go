package configparser

import (
	"bufio"
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/adapter/config"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/types"
	interfaces "github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/interface"
	"github.com/TlexCypher/my-tmux-sessionizer/internal/usecase/params"
)

const (
	ConfigPrefix = "default="
)

type ConfigParser struct {
	fileIORepository interfaces.FileIORepository
	env              config.Env
}

func NewConfigParser(fileIORepository interfaces.FileIORepository, env config.Env) *ConfigParser {
	return &ConfigParser{
		fileIORepository: fileIORepository,
		env:              env,
	}
}

func (c *ConfigParser) ReadConfig(ctx context.Context, configFileEnvKey string) (*config.Config, error) {
	configFileAbs, err := c.env.Get(configFileEnvKey)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(configFileAbs)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	projectList := []string{}

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, ConfigPrefix) {
			continue
		}

		seq := strings.Split(strings.TrimPrefix(line, ConfigPrefix), ",")
		projectList = append(projectList, seq...)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return c.parse(ctx, projectList)
}

func (c *ConfigParser) parse(ctx context.Context, projectList []string) (*config.Config, error) {
	config := config.NewConfig()

	for _, p := range projectList {
		tp := strings.TrimSpace(p)
		if len(tp) == 0 {
			continue
		}

		tp, err := c.fileIORepository.ExpandTildeAsHomeDir(ctx, &params.ExpandTildeAsHomeDirParams{Path: tp})
		if err != nil {
			return nil, err
		}

		absPath, err := filepath.Abs(tp)
		if err != nil {
			return nil, err
		}

		// Record the entry even when its directory is gone: it still lives in
		// the config file, so re-registering it would duplicate the line.
		config.Registered = append(config.Registered, types.NewString(absPath))

		if err := c.fileIORepository.Exists(ctx, &params.ExistsParams{Path: absPath}); err != nil {
			// NOTE: registered directory might be deleted, we need to skip in this case.
			continue
		}

		entries, err := os.ReadDir(absPath)
		if err != nil {
			return nil, err
		}

		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			path := filepath.Join(absPath, e.Name())
			if err := c.fileIORepository.Exists(ctx, &params.ExistsParams{Path: path}); err != nil {
				return nil, err
			}
			c.createProjects(ctx, config, path)
		}
	}

	return config, nil
}

func (c *ConfigParser) createProjects(_ context.Context, config *config.Config, path string) {
	config.Projects = append(config.Projects, types.NewString(path))
}
