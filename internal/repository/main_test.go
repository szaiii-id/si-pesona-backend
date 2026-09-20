package repository

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	// Import library golang-migrate
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

var testDB *pgxpool.Pool

func TestMain(m *testing.M) {
	// 1. Load file .env dari root folder backend (mundur 2 tingkat dari internal/repository)
	_ = godotenv.Load("../../.env")

	// 2. Ambil kredensial dari .env, berikan fallback ke akun sipesona_dev Anda jika kosong
	dbUser := os.Getenv("POSTGRES_USER")
	if dbUser == "" {
		dbUser = "sipesona_dev"
	}

	dbPass := os.Getenv("POSTGRES_PASSWORD")
	if dbPass == "" {
		dbPass = "sipesona04!"
	}

	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}

	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}

	// 3. KUNCI NAMA DB: Wajib menggunakan database testing yang terisolasi
	dbName := "sipesona_test"

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPass, dbHost, dbPort, dbName)

	// Opsi override jika menggunakan TEST_DATABASE_URL di environment CI/CD
	if envURL := os.Getenv("TEST_DATABASE_URL"); envURL != "" {
		dsn = envURL
	}

	// ========================================================
	// 4. AUTO-MIGRATE MENGGUNAKAN GOLANG-MIGRATE (UP)
	// ========================================================
	// Mundur 2 tingkat (../../migrations) untuk mencapai folder migrasi di root backend
	migrator, err := migrate.New("file://../../migrations", dsn)
	if err != nil {
		log.Fatalf("Gagal inisialisasi migrasi: %v", err)
	}

	// Jalankan migrate up
	err = migrator.Up()
	if err != nil && err != migrate.ErrNoChange {
		log.Fatalf("Gagal menjalankan migrate up di DB test: %v", err)
	}
	log.Println("Migrasi (UP) berhasil dieksekusi di database test.")
	// ========================================================

	// 5. Buat koneksi pool pgx untuk digunakan oleh seluruh file test di folder ini
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	testDB, err = pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("Gagal terhubung ke database test: %v", err)
	}

	// Pastikan koneksi benar-benar hidup
	if err := testDB.Ping(ctx); err != nil {
		log.Fatalf("Database test ping gagal: %v", err)
	}

	// 6. Jalankan seluruh fungsi TestXxx di folder repository
	code := m.Run()

	// 7. Teardown: Tutup koneksi setelah seluruh test selesai
	testDB.Close()
	os.Exit(code)
}
