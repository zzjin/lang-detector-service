package database

import (
	"container/list"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/labring/lang-detector-service/internal/types"
)

// Cache handles cache operations backed by a SQL database.
type Cache struct {
	db         *sqlx.DB
	mu         sync.RWMutex
	mem        map[CacheKey]*list.Element
	lru        *list.List
	maxEntries int
}

type lruEntry struct {
	key   CacheKey
	value *CachedResult
}

// NewCache creates a new cache instance with a bounded LRU (default 10k entries).
func NewCache(db *sqlx.DB) *Cache {
	return &Cache{
		db:         db,
		mem:        make(map[CacheKey]*list.Element),
		lru:        list.New(),
		maxEntries: 10000,
	}
}

// Get retrieves a cached result by repo URL and ref.
func (c *Cache) Get(ctx context.Context, repoURL, ref string) (*CachedResult, error) {
	key := ToCacheKey(repoURL, ref)

	if res := c.getFromMem(key); res != nil {
		return res, nil
	}

	var entry CacheEntry
	query := `
		SELECT id, repo_url, ref, language, confidence, evidence, created_at, updated_at
		FROM detection_cache
		WHERE repo_url = $1 AND ref = $2
		ORDER BY created_at DESC
		LIMIT 1
	`

	err := c.db.GetContext(ctx, &entry, query, key.RepoURL, key.Ref)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to query cache: %w", err)
	}

	var evidence types.Evidence
	if entry.Evidence != "" {
		if err := json.Unmarshal([]byte(entry.Evidence), &evidence); err != nil {
			return nil, fmt.Errorf("failed to unmarshal evidence: %w", err)
		}
	}

	res := &CachedResult{
		Language:   entry.Language,
		Confidence: entry.Confidence,
		Evidence:   evidence,
	}

	c.setMem(key, res)

	return copyCachedResult(res), nil
}

// Set stores a detection result in the cache.
func (c *Cache) Set(ctx context.Context, repoURL, ref string, result *types.DetectResult) error {
	key := ToCacheKey(repoURL, ref)
	copyRes := &CachedResult{
		Language:   result.Language,
		Confidence: result.Confidence,
		Evidence:   result.Evidence,
	}

	// Update in-memory cache immediately.
	c.setMem(key, copyRes)

	// If no DB, stop here.
	if c.db == nil {
		return nil
	}

	// Marshal evidence once before async write.
	evidenceJSON, err := json.Marshal(result.Evidence)
	if err != nil {
		return fmt.Errorf("failed to marshal evidence: %w", err)
	}

	// Persist to DB asynchronously to avoid blocking hot path.
	go func(k CacheKey, evJSON []byte) {
		writeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := c.upsertDB(writeCtx, k, copyRes, evJSON); err != nil {
			log.Printf("async DB cache upsert failed for %s@%s: %v", k.RepoURL, k.Ref, err)
		}
	}(key, evidenceJSON)

	return nil
}

func (c *Cache) upsertDB(ctx context.Context, key CacheKey, res *CachedResult, evidenceJSON []byte) error {
	now := time.Now()

	query := `
		INSERT INTO detection_cache (repo_url, ref, language, confidence, evidence, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (repo_url, ref)
		DO UPDATE SET
			language = EXCLUDED.language,
			confidence = EXCLUDED.confidence,
			evidence = EXCLUDED.evidence,
			updated_at = EXCLUDED.updated_at
	`

	_, err := c.db.ExecContext(ctx, query,
		key.RepoURL,
		key.Ref,
		res.Language,
		res.Confidence,
		string(evidenceJSON),
		now,
		now,
	)
	if err != nil {
		return err
	}

	return nil
}

func (c *Cache) getFromMem(key CacheKey) *CachedResult {
	c.mu.RLock()
	if elem, ok := c.mem[key]; ok {
		c.lru.MoveToFront(elem)
		res := elem.Value.(*lruEntry).value
		copyRes := copyCachedResult(res)
		c.mu.RUnlock()
		return copyRes
	}
	c.mu.RUnlock()
	return nil
}

func (c *Cache) setMem(key CacheKey, res *CachedResult) {
	c.mu.Lock()
	if elem, ok := c.mem[key]; ok {
		// Update existing and move to front.
		elem.Value.(*lruEntry).value = copyCachedResult(res)
		c.lru.MoveToFront(elem)
	} else {
		// Insert new at front.
		elem := c.lru.PushFront(&lruEntry{key: key, value: copyCachedResult(res)})
		c.mem[key] = elem
		// Evict if over capacity.
		for c.lru.Len() > c.maxEntries {
			tail := c.lru.Back()
			if tail == nil {
				break
			}
			c.removeElement(tail)
		}
	}
	c.mu.Unlock()
}

func (c *Cache) removeElement(elem *list.Element) {
	entry := elem.Value.(*lruEntry)
	delete(c.mem, entry.key)
	c.lru.Remove(elem)
}

func copyCachedResult(res *CachedResult) *CachedResult {
	if res == nil {
		return nil
	}
	filesCopy := make([]string, len(res.Evidence.Files))
	copy(filesCopy, res.Evidence.Files)

	return &CachedResult{
		Language:   res.Language,
		Confidence: res.Confidence,
		Evidence: types.Evidence{
			Files:  filesCopy,
			Reason: res.Evidence.Reason,
		},
	}
}
