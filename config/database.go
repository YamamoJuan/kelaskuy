package config

import (
	"log"
	"os"

	"smart-class-schedule-analyzer/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDatabase membuka koneksi database.
// Local development:
// - Jika DATABASE_URL kosong, pakai SQLite.
//
// Production/Render:
// - Jika DATABASE_URL ada, pakai PostgreSQL Neon.
func InitDatabase() (*gorm.DB, error) {
	var db *gorm.DB
	var err error

	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL != "" {
		log.Println("🔌 Menggunakan PostgreSQL dari DATABASE_URL")

		db, err = gorm.Open(postgres.Open(databaseURL), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		})
	} else {
		log.Println("🔌 DATABASE_URL kosong, menggunakan SQLite lokal")

		db, err = gorm.Open(sqlite.Open("schedules.db"), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		})
	}

	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&models.Schedule{},
		&models.StudentProfile{},
	); err != nil {
		return nil, err
	}

	log.Println("✅ Database berhasil diinisialisasi")
	return db, nil
}