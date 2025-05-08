package database

import (
	"log"

	"github.com/RyeT7/WEB-RU-242/internal/domain/entities"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	// err := db.Migrator().DropTable(entities.User{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err := db.AutoMigrate(&entities.User{})
	if err != nil {
		log.Fatal(err)
	}

	// err = db.Migrator().DropTable(entities.SecurityQuestions{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err = db.AutoMigrate(&entities.SecurityQuestions{})
	if err != nil {
		log.Fatal(err)
	}
	questions := []entities.SecurityQuestions{
		{QuestionContent: "What was the name of your first pet?"},
		{QuestionContent: "What city were you born in?"},
		{QuestionContent: "What is your favorite video game?"},
		{QuestionContent: "What was the name of your first school?"},
		{QuestionContent: "What was your childhood nickname?"},
	}
	for _, question := range questions {
		db.FirstOrCreate(&question, entities.SecurityQuestions{QuestionContent: question.QuestionContent})
	}

	// err = db.Migrator().DropTable(entities.UserSecurity{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err = db.AutoMigrate(&entities.UserSecurity{})
	if err != nil {
		log.Fatal(err)
	}
}
