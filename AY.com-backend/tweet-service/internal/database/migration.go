package database

import (
	"log"

	"github.com/RyeT7/WEB-RU-242/tweet-service/internal/domain/entities"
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

	// err := db.Migrator().DropTable(entities.Tweet{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err = db.AutoMigrate(&entities.Tweet{})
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

	// err = db.Migrator().DropTable(entities.TweetCategory{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err = db.AutoMigrate(&entities.TweetCategory{})
	if err != nil {
		log.Fatal(err)
	}

	// err = db.Migrator().DropTable(entities.RichText{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err = db.AutoMigrate(&entities.RichText{})
	if err != nil {
		log.Fatal(err)
	}

	// err = db.Migrator().DropTable(entities.TweetHashtags{})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	err = db.AutoMigrate(&entities.TweetHashtags{})
	if err != nil {
		log.Fatal(err)
	}
}
