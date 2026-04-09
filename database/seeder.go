package database

import "database/sql"

func Seed(db *sql.DB) error {
	// Cek apakah data sudah ada agar tidak duplikat saat restart
	var count int
	db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
	if count > 0 {
		return nil
	}

	query := `
		INSERT INTO products (name, type, price) VALUES 
		('Apel', 'Buah', 10000),
		('Bayam', 'Sayuran', 5000),
		('Ayam', 'Protein', 25000),
		('Keripik', 'Snack', 15000); 
	`
	_, err := db.Exec(query)
	return err
}
