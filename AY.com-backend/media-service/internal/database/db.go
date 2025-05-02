package database

import (
	"log"

	storage_go "github.com/supabase-community/storage-go"
)

func InitStorage(supabaseURL string, supabaseKey string, bucket string) (*storage_go.Client, error) {
	client := storage_go.NewClient(supabaseURL, supabaseKey, nil)

	_, err := client.GetBucket(bucket)
	log.Print(client.ListBuckets())
	if err != nil {
		return nil, err
	}

	return client, nil
}
