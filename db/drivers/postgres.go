package drivers

import (
	"fmt"
	"github.com/mi-web-89/abrar-sholat/db/models"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DBConfig struct {
	Username string
	Password string
	Database string
	Host     string
	Port     string
}

func (config *DBConfig) InitDB() *gorm.DB {
	var err error

	var dsn string = fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s",
		config.Host,
		config.Username,
		config.Password,
		config.Database,
		config.Port,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})

	if err != nil {
		log.Fatalf("error when connecting to the database: %s\n", err)
	}

	log.Println("connected to the database")

	return db
}

func MigrateDB(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.User{},
		&models.Child{},
		&models.PrayerRecord{},
		&models.ChildBadge{},
		&models.PrayerScheduleDay{},
	)

	if err != nil {
		log.Fatalf("database migration failed: %v\n", err)
	}

	// AutoMigrate never drops columns. Remove the legacy starter address-region
	// columns explicitly so existing databases match the current User model.
	if err := db.Exec(`
		ALTER TABLE users
			DROP COLUMN IF EXISTS province_id,
			DROP COLUMN IF EXISTS city_id,
			DROP COLUMN IF EXISTS district_id
	`).Error; err != nil {
		log.Fatalf("database migration failed: %v\n", err)
	}

	log.Println("database migration succeed")
}

func CloseDB(db *gorm.DB) error {
	database, err := db.DB()

	if err != nil {
		log.Printf("error when getting the database instance: %v", err)
		return err
	}

	if err := database.Close(); err != nil {
		log.Printf("error when closing the database connection: %v", err)
		return err
	}

	log.Println("database connection is closed")

	return nil
}
