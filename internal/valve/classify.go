package valve

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("valvebank retryable")

// WrapRetryable marks err as retryable for the valve manifold while keeping
// the root cause reachable. The previous form, fmt.Errorf("%s: %w", op,
// ErrRetryable), wrapped only ErrRetryable and dropped the passed-in err —
// that is the cross-layer error-propagation breakpoint: ClassifyOutcome could
// still bucket the outcome (it checks IsRetryable), but the actual cause was
// unreachable via errors.Is/errors.As, so logging and retries saw "outbound:
// valvebank retryable" with no underlying error. Wrapping both ErrRetryable and
// err preserves the full chain so the cause survives the wrapping boundary.
func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	return fmt.Errorf("%s: %w: %w", op, ErrRetryable, err)
}

func IsRetryable(err error) bool {
	return errors.Is(err, ErrRetryable)
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	if IsRetryable(err) {
		return "retry"
	}
	return "terminal"
}
