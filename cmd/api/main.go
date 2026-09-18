package main

import (
	"log"
	"net/http"

	"si-pesona-backend/internal/config"
	"si-pesona-backend/internal/handler"
)

func main() {
	// 1. Inisialisasi Database Pool
	dbPool := config.ConnectDB()
	defer dbPool.Close()

	// 2. Inisialisasi Router (Mengambil dari handler/router.go)
	r := handler.SetupRouter(dbPool)

	// 3. Jalankan Server
	log.Println("SI-PESONA Backend Server is running on port 8080...")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
