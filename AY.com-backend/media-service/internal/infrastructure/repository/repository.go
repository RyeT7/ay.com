package repository

import (
	"bytes"

	storage_go "github.com/supabase-community/storage-go"
)

type MediaRepository struct {
	supabase *storage_go.Client
	bucket   string
}

func NewMediaRepository(client *storage_go.Client, bucket string) *MediaRepository {
	return &MediaRepository{
		supabase: client,
		bucket:   bucket,
	}
}

func (r *MediaRepository) UploadFile(filePath string, fileContent []byte, contentType string) (string, error) {
	_, err := r.supabase.UploadFile(
		r.bucket,
		filePath,
		bytes.NewReader(fileContent),
		storage_go.FileOptions{
			ContentType: &contentType,
		},
	)
	if err != nil {
		return "", err
	}

	url := r.supabase.GetPublicUrl(r.bucket, filePath).SignedURL

	return url, nil
}
