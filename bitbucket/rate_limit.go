package bitbucket

import (
	"context"
	"fmt"

	forge "github.com/0xDevNinja/omniforge"
)

func (f *bitbucketForge) GetRateLimit(ctx context.Context) (*forge.RateLimit, error) {
	return nil, fmt.Errorf("getting rate limit: %w", forge.ErrNotSupported)
}
