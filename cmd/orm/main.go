package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// GORM mapping type moved to package scope so methods can be declared on it.
type GormUser struct {
	ID        int `gorm:"primaryKey"`
	Email     sql.NullString
	CreatedAt time.Time
}

func (GormUser) TableName() string {
	return "users"
}

func main() {
	// Update these values for your environment
	dsn := "host=localhost port=5432 user=javy password=123123 sslmode=disable"

	//------------------------
	gormDSN := dsn + " dbname=aier_development"
	gdb, err := gorm.Open(postgres.Open(gormDSN), &gorm.Config{})
	if err != nil {
		log.Fatal("gorm open:", err)
	}

	// access underlying *sql.DB for any tuning
	// sqlDBg, err := gdb.DB()
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// defer sqlDBg.Close()
	// sqlDBg.SetConnMaxLifetime(5 * time.Minute)

	var gusers []GormUser
	if err := gdb.WithContext(context.Background()).Limit(100).Find(&gusers).Error; err != nil {
		log.Fatal("gorm query:", err)
	}

	fmt.Println("mapped users (GORM):")
	for _, u := range gusers {
		fmt.Printf(" - ID=%d Email=%s CreatedAt=%s\n", u.ID, u.Email.String, u.CreatedAt)
	}
}
