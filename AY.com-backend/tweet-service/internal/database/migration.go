package database

import (
	"log"

	"github.com/RyeT7/WEB-RU-242/tweet-service/internal/domain/entities"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	// err := db.Migrator().DropTable(entities.Tweet{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err := db.AutoMigrate(&entities.Tweet{})
	if err != nil {
		log.Fatal(err)
	}

	// err = db.Migrator().DropTable(entities.TweetMessage{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err = db.AutoMigrate(&entities.TweetMessage{})
	if err != nil {
		log.Fatal(err)
	}

	// err = db.Migrator().DropTable(entities.TweetPoll{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err = db.AutoMigrate(&entities.TweetPoll{})
	if err != nil {
		log.Fatal(err)
	}

	// err = db.Migrator().DropTable(entities.Retweet{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err = db.AutoMigrate(&entities.Retweet{})
	if err != nil {
		log.Fatal(err)
	}
}
