package database

import (
	"database/sql"
	"time"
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
