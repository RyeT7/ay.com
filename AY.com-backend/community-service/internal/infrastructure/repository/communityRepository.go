package repository

import "gorm.io/gorm"

type CommunityRepository struct {
	Database *gorm.DB
}

func NewCommunityRepository(db *gorm.DB) *CommunityRepository {
	return &CommunityRepository{
		Database: db,
	}
}
