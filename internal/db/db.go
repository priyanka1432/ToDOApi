package db

import (
	"log"

	"github.com/Priyanka/todoApi/internal/task/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitDb() *gorm.DB {

	dsn := "root:root@tcp(127.0.0.1:3306)/todoapi?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	if err := db.AutoMigrate(&model.Task{}); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}
	return db

}
