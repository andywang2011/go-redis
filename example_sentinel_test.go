package redis_test

import (
	"context"
	"fmt"

	"github.com/andywang2011/go-redis"
)

// Sentinel failover client (needs running Sentinel and Redis, so it is
// compiled but not run).
func ExampleNewClient_sentinel() {
	cfg := redis.Config{
		MasterName:    "mymaster",
		SentinelAddrs: []string{"127.0.0.1:26379", "127.0.0.1:26380"},
	}
	cli, err := redis.NewClient(context.Background(), cfg)
	if err != nil {
		fmt.Println("unavailable:", err)
		return
	}
	defer cli.Close()
	if err := cli.Ping(context.Background()).Err(); err != nil {
		fmt.Println("ping failed:", err)
		return
	}
	fmt.Println("sentinel ok")
}
