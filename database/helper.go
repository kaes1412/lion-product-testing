package database

import (
	"database/sql"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

func WaitDB(db *sql.DB) {
	for i := 0; i < 10; i++ {
		if err := db.Ping(); err == nil {
			return
		}
		time.Sleep(2 * time.Second)
	}
	panic("DB not ready")
}

func WaitRedis(rdb *redis.Client) {
	ctx := context.Background()

	for i := 0; i < 10; i++ {
		if err := rdb.Ping(ctx).Err(); err == nil {
			return
		}
		log.Println("Waiting for Redis...")
		time.Sleep(2 * time.Second)
	}

	panic("Redis not ready")
}
