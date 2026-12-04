package validate

import (
	"errors"
	"testing"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/types"
)

func TestValidateSessionName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{
			name:    "Accept plain name",
			input:   "my-project",
			wantErr: nil,
		},
		{
			name:    "Reject empty name",
			input:   "",
			wantErr: ErrInvalidSessionName,
		},
		{
			name:    "Reject whitespace-only name",
			input:   "   ",
			wantErr: ErrInvalidSessionName,
		},
		{
			name:    "Reject name containing colon",
			input:   "my:project",
			wantErr: ErrInvalidSessionName,
		},
		{
			name:    "Reject name containing dot",
			input:   "my.project",
			wantErr: ErrInvalidSessionName,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := ValidateSessionName(types.NewString(tt.input))
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateSessionName(%q) error = %v, want %v", tt.input, err, tt.wantErr)
			}
		})
	}
}
