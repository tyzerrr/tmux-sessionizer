package validate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/adapter/config/configparser"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()

	configFileAbs := filepath.Join(t.TempDir(), ".tmux-sessionizer")
	if err := os.WriteFile(configFileAbs, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return configFileAbs
}

func TestValidateConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
		wantErr error
	}{
		{
			name:    "Accept valid prefix with entries",
			content: configparser.ConfigPrefix + "/home/user/project",
			wantErr: nil,
		},
		{
			name:    "Accept prefix only",
			content: configparser.ConfigPrefix,
			wantErr: nil,
		},
		{
			name:    "Reject empty file",
			content: "",
			wantErr: cmpopts.AnyError,
		},
		{
			name:    "Reject wrong prefix",
			content: "not a tmux-sessionizer config\n",
			wantErr: cmpopts.AnyError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := ValidateConfig(writeConfig(t, tt.content))

			if diff := cmp.Diff(tt.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("ValidateConfig() error mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValidateConfig_MissingFile_ReturnsError(t *testing.T) {
	t.Parallel()

	err := ValidateConfig(filepath.Join(t.TempDir(), ".tmux-sessionizer"))

	if diff := cmp.Diff(cmpopts.AnyError, err, cmpopts.EquateErrors()); diff != "" {
		t.Errorf("ValidateConfig() error mismatch (-want +got):\n%s", diff)
	}
}
