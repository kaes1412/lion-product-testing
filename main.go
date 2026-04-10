package main

import (
	"lion-product-testing/database"
	rep "lion-product-testing/repository/product"
	"lion-product-testing/server"
	use "lion-product-testing/usecase/product"
	"log"
)

func main() {
	db, err := database.NewMySQL()
	if err != nil {
		log.Fatalf("Cannot connect to MySQL: %v", err)
	}
	defer db.Close()
	database.WaitDB(db)

	database.RunMigration(db)
	database.Seed(db)

	redisClient := database.NewRedis()
	defer redisClient.Close()
	database.WaitRedis(redisClient)

	productRepo := rep.NewProductRepository(db)
	productUsecase := use.NewProductUsecase(productRepo, redisClient)
	productHandler := server.NewProductHandler(productUsecase)

	router := server.SetupRouter(productHandler)

	log.Println("Server running on port 8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
