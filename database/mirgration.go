package database

import "database/sql"

func RunMigration(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS products (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			type ENUM( 'Sayuran', 'Protein', 'Buah', 'Snack') NOT NULL,
			price DECIMAL(10,2) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			-- Indexing untuk mempercepat filter dan sorting
			INDEX idx_name (name),
			INDEX idx_type (type),
			INDEX idx_price (price),
			INDEX idx_created_at (created_at)
		);`
	_, err := db.Exec(query)
	return err
}
