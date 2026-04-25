package main

import (
	"log"
	"os"

	"smart-class-schedule-analyzer/config"
	"smart-class-schedule-analyzer/internal/routes"
)

func main() {
	db, err := config.InitDatabase()
	if err != nil {
		log.Fatalf("Gagal inisialisasi database: %v", err)
	}

	router := routes.SetupRouter(db)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("✅ Server berjalan di port %s", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}