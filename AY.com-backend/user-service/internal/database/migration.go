package database

import (
	"log"

	"github.com/RyeT7/WEB-RU-242/internal/domain/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	err := db.Exec(`
		CREATE OR REPLACE FUNCTION damerau_levenshtein(s1 TEXT, s2 TEXT)
			RETURNS INTEGER AS $$
			DECLARE
				i INTEGER;
				j INTEGER;
				cost INTEGER;
				d INTEGER[][];
			BEGIN
				d := ARRAY_FILL(0, ARRAY[LENGTH(s1) + 1, LENGTH(s2) + 1]);

				FOR i IN 0..LENGTH(s1) LOOP
					d[i + 1][1] := i;
				END LOOP;

				FOR j IN 0..LENGTH(s2) LOOP
					d[1][j + 1] := j;
				END LOOP;

				FOR i IN 1..LENGTH(s1) LOOP
					FOR j IN 1..LENGTH(s2) LOOP
						IF SUBSTRING(s1, i, 1) = SUBSTRING(s2, j, 1) THEN
							cost := 0;
						ELSE
							cost := 1;
						END IF;

						d[i + 1][j + 1] := LEAST(
							d[i][j + 1] + 1,
							d[i + 1][j] + 1,
							d[i][j] + cost
						);

						IF i > 1 AND j > 1 AND SUBSTRING(s1, i, 1) = SUBSTRING(s2, j - 1, 1) AND SUBSTRING(s1, i - 1, 1) = SUBSTRING(s2, j, 1) THEN
							d[i + 1][j + 1] := LEAST(
								d[i + 1][j + 1],
								d[i - 1][j - 1] + 1
							);
						END IF;
					END LOOP;
				END LOOP;

				RETURN d[LENGTH(s1) + 1][LENGTH(s2) + 1];
			END;
		$$ LANGUAGE plpgsql IMMUTABLE STRICT;
	`).Error
	if err != nil {
		log.Fatal(err)
	}

	// err := db.Migrator().DropTable(entities.User{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err = db.AutoMigrate(&entities.User{})
	if err != nil {
		log.Fatal(err)
	}
	db.FirstOrCreate(&entities.User{
		UserID:   uuid.New(),
		Name:     "Admin",
		Username: "admin",
		Email:    "admin@gmail.com",
		Password: "adminadmin123@",
		Gender:   "male",
		Role:     "admin",
	}, entities.User{Email: "admin@gmail.com"})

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
	// }	err = db.AutoMigrate(&entities.UserSecurity{})
	if err != nil {
		log.Fatal(err)
	}

	err = db.AutoMigrate(&entities.VerifiedUser{})
	if err != nil {
		log.Fatal(err)
	}

	err = db.AutoMigrate(&entities.PremiumRequest{})
	if err != nil {
		log.Fatal(err)
	}

	err = db.AutoMigrate(&entities.BannedUser{})
	if err != nil {
		log.Fatal(err)
	}

	err = db.AutoMigrate(&entities.UserSettings{})
	if err != nil {
		log.Fatal(err)
	}
}
