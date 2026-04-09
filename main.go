package main

import (
	"lion-product-testing/database"
	rep "lion-product-testing/repository/product"
	"lion-product-testing/server"
	use "lion-product-testing/usecase/product"
	"log"
)

func main() {
	// 1. Init MySQL
	db, err := database.NewMySQL()
	if err != nil {
		log.Fatalf("Cannot connect to MySQL: %v", err)
	}
	defer db.Close()

	// Run Migration & Seeder
	database.RunMigration(db)
	database.Seed(db)

	// 2. Init Redis
	redisClient := database.NewRedis()
	defer redisClient.Close()

	// 3. Dependency Injection (Manual)
	productRepo := rep.NewProductRepository(db)
	productUsecase := use.NewProductUsecase(productRepo, redisClient)
	productHandler := server.NewProductHandler(productUsecase)

	// 4. Setup Router Gin
	router := server.SetupRouter(productHandler)

	// 5. Start Server
	log.Println("Server running on port 8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
