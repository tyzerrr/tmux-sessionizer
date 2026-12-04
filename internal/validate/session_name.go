package validate

import (
	"errors"
	"fmt"
	"strings"

	"github.com/TlexCypher/my-tmux-sessionizer/internal/types"
)

// tmux uses ':' and '.' as target separators (session:window.pane),
// so a session name containing them can't be addressed with -t.
const forbiddenSessionNameChars = ":."

var ErrInvalidSessionName = errors.New("invalid session name")

func ValidateSessionName(name types.String) error {
	if name.Value() == "" {
		return fmt.Errorf("%w: must not be empty", ErrInvalidSessionName)
	}
	if strings.ContainsAny(name.Value(), forbiddenSessionNameChars) {
		return fmt.Errorf("%w: %q must not contain any of %q", ErrInvalidSessionName, name.Value(), forbiddenSessionNameChars)
	}
	return nil
}
