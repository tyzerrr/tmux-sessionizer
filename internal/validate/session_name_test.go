package validate

import (
	"testing"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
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

			if diff := cmp.Diff(tt.wantErr, err, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("ValidateSessionName(%q) error mismatch (-want +got):\n%s", tt.input, diff)
			}
		})
	}
}
