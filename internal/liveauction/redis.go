package liveauction

import (
	"context"
	"os"
	"strings"

	"github.com/redis/go-redis/v9"
)

const keyPrefix = "pramool:auction:"

// ClearAuctions removes live bidder leaderboard keys so clients stop seeing active rooms.
func ClearAuctions(ctx context.Context, auctionIDs []string) {
	url := redisURLFromEnv()
	if url == "" || len(auctionIDs) == 0 {
		return
	}
	opts, err := redis.ParseURL(url)
	if err != nil {
		return
	}
	client := redis.NewClient(opts)
	defer client.Close()

	keys := make([]string, 0, len(auctionIDs)*2)
	for _, id := range auctionIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		keys = append(keys, keyPrefix+id+":rank", keyPrefix+id+":meta")
	}
	if len(keys) == 0 {
		return
	}
	_ = client.Del(ctx, keys...).Err()
}

func redisURLFromEnv() string {
	if u := strings.TrimSpace(os.Getenv("REDIS_URL")); u != "" {
		return u
	}
	addr := strings.TrimSpace(os.Getenv("REDIS_ADDR"))
	if addr == "" {
		return ""
	}
	return "redis://" + addr + "/0"
}
