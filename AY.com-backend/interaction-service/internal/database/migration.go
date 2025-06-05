package database

import (
	"log"

	"github.com/RyeT7/WEB-RU-242/interaction-service/internal/domain/entities"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	// err := db.Migrator().DropTable(entities.Like{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err := db.AutoMigrate(&entities.Like{})
	if err != nil {
		log.Fatal(err)
	}

	// err = db.Migrator().DropTable(entities.Bookmark{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err = db.AutoMigrate(&entities.Bookmark{})
	if err != nil {
		log.Fatal(err)
	}

	// err = db.Migrator().DropTable(entities.Follow{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err = db.AutoMigrate(&entities.Follow{})
	if err != nil {
		log.Fatal(err)
	}
}
