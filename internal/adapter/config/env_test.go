package config

import (
	"log/slog"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestEnv_Set_InitializesStorage(t *testing.T) {
	t.Parallel()

	type result struct {
		Value string
		Err   error
	}

	tests := []struct {
		name   string
		values *map[string]string
		want   result
	}{
		{
			name:   "Initialize storage when map pointer is nil",
			values: nil,
			want:   result{Value: "value", Err: nil},
		},
		{
			name:   "Initialize storage when pointed map is nil",
			values: new(map[string]string),
			want:   result{Value: "value", Err: nil},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			env := NewEnv(slog.New(slog.DiscardHandler), tt.values)

			env.Set("key", "value")

			value, err := env.Get("key")
			got := result{Value: value, Err: err}

			if diff := cmp.Diff(tt.want, got, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("Env.Get() after Set() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
