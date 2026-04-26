package bitbucket

import (
	"context"
	"errors"
	"testing"

	forge "github.com/0xDevNinja/omniforge"
)

func TestBitbucketRateLimitNotSupported(t *testing.T) {
	f := New("test-token", nil)
	_, err := f.GetRateLimit(context.Background())
	if !errors.Is(err, forge.ErrNotSupported) {
		t.Fatalf("expected ErrNotSupported, got %v", err)
	}
}
