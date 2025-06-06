package database

import (
	"log"

	"github.com/RyeT7/WEB-RU-242/chat-service/internal/domain/entities"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	// err := db.Migrator().DropTable(entities.Chatroom{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err := db.AutoMigrate(&entities.Chatroom{})
	if err != nil {
		log.Fatal(err)
	}

	// err = db.Migrator().DropTable(entities.ChatroomDetail{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err = db.AutoMigrate(&entities.ChatroomDetail{})
	if err != nil {
		log.Fatal(err)
	}

	// err = db.Migrator().DropTable(entities.Message{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err = db.AutoMigrate(&entities.Message{})
	if err != nil {
		log.Fatal(err)
	}
}
