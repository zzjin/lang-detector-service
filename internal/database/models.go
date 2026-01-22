package database

import (
	"time"

	"github.com/labring/lang-detector-service/internal/types"
)

// CacheEntry represents a cached detection result.
type CacheEntry struct {
	ID         int64     `db:"id"`
	RepoURL    string    `db:"repo_url"`
	Ref        string    `db:"ref"`
	Language   string    `db:"language"`
	Confidence float64   `db:"confidence"`
	Evidence   string    `db:"evidence"`
	CreatedAt  time.Time `db:"created_at"`
	UpdatedAt  time.Time `db:"updated_at"`
}

// CacheKey represents the composite key for cache lookup.
type CacheKey struct {
	RepoURL string
	Ref     string
}

// ToCacheKey creates a cache key from repo URL and ref.
func ToCacheKey(repoURL, ref string) CacheKey {
	if ref == "" {
		ref = "HEAD"
	}
	return CacheKey{RepoURL: repoURL, Ref: ref}
}

// CachedResult is the cached detection result returned to the service.
type CachedResult struct {
	Language   string
	Confidence float64
	Evidence   types.Evidence
}
