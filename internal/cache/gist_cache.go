package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/snipshare/snipshare/internal/models"
)

const GistTTL = 10 * time.Minute

type GistCache struct {
	c *Cache
}

func NewGistCache(c *Cache) *GistCache {
	return &GistCache{c: c}
}

func (g *GistCache) GetGist(ctx context.Context, shortCode string) (*models.GistWithFiles, error) {
	data, err := g.c.Get(ctx, gistKey(shortCode))
	if errors.Is(err, ErrCacheMiss) {
		return nil, ErrCacheMiss
	}
	if err != nil {
		return nil, err
	}
	var gist models.GistWithFiles
	if err := json.Unmarshal([]byte(data), &gist); err != nil {
		return nil, err
	}
	return &gist, nil
}

func (g *GistCache) SetGist(ctx context.Context, shortCode string, gist *models.GistWithFiles) error {
	data, err := json.Marshal(gist)
	if err != nil {
		return err
	}
	return g.c.Set(ctx, gistKey(shortCode), string(data), GistTTL)
}

func (g *GistCache) InvalidateGist(ctx context.Context, shortCode string) error {
	return g.c.Delete(ctx, gistKey(shortCode))
}

func (g *GistCache) IncrementViewCount(ctx context.Context, gistID string) (int64, error) {
	return g.c.rdb.Incr(ctx, viewKey(gistID)).Result()
}

// FlushViewCounts returns all accumulated view counts and resets them.
func (g *GistCache) FlushViewCounts(ctx context.Context) (map[string]int64, error) {
	keys, err := g.c.rdb.Keys(ctx, "views:*").Result()
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64, len(keys))
	pipe := g.c.rdb.Pipeline()
	cmds := make([]*redis.StringCmd, len(keys))

	for i, key := range keys {
		cmds[i] = pipe.GetDel(ctx, key)
	}

	if _, err := pipe.Exec(ctx); err != nil && !errors.Is(err, redis.Nil) {
		return nil, fmt.Errorf("flush view counts: %w", err)
	}

	for i, key := range keys {
		gistID := key[len("views:"):]
		val, err := cmds[i].Int64()
		if err == nil && val > 0 {
			counts[gistID] = val
		}
	}
	return counts, nil
}

func gistKey(shortCode string) string {
	return "gist:" + shortCode
}

func viewKey(gistID string) string {
	return "views:" + gistID
}
