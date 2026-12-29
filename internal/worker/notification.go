package worker

import (
	"context"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

func StartNotificationWorker(client *redis.Client) {
	go func() {
		ctx := context.Background()
		for {
			result, err := client.BRPop(ctx, 0, "notifications").Result()
			if err != nil {
				log.Printf("notification worker: redis error: %v", err)
				time.Sleep(2 * time.Second)
				continue
			}
			if len(result) == 2 {
				// Replace this log with an email/SMS provider in a later phase.
				log.Printf("[NOTIFICATION] %s", result[1])
			}
		}
	}()
}
