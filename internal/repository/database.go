package repository

import (
	"fmt"

	"gitlab.arorms.cn/arorms/applications/blog/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(c config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s", c.Host, c.Port, c.Username, c.Password, c.Name)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	return db, nil
}
