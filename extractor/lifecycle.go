package extractor

import (
	"time"
	"example.com/go65/manifest"
)

func Expire(store *manifest.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
