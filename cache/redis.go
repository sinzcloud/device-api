package cache

import (
	"os"

	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client

func init() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	RDB = redis.NewClient(&redis.Options{
		Addr: addr,
	})
}

