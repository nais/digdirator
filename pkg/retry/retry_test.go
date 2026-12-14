package retry

import (
	"context"
	"testing"
	"time"
)

func TestWithMaxDurationPassesDeadlineToAttempt(t *testing.T) {
	err := Fibonacci(time.Second).WithMaxDuration(time.Minute).Do(t.Context(), func(ctx context.Context) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("retry attempt has no deadline")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
