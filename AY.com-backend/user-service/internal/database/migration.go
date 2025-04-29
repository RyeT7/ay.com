package database

import (
	"log"

	"github.com/RyeT7/WEB-RU-242/internal/domain/entities"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	err := db.Migrator().DropTable(entities.User{})
	if err != nil {
		log.Fatal(err)
	}
	err = db.AutoMigrate(&entities.User{})
	if err != nil {
		log.Fatal(err)
	}
}
