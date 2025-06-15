package repository

import (
	"context"
	"errors"

	"github.com/RyeT7/WEB-RU-242/community/internal/domain/entities"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type CommunityRepository struct {
	Database *gorm.DB
}

func NewCommunityRepository(db *gorm.DB) *CommunityRepository {
	return &CommunityRepository{
		Database: db,
	}
}

func (r *CommunityRepository) GetCommunities(ctx context.Context, byUser bool, userId string, byCategories bool, categories []string, byTitle bool, title string, communityType []string, userFilterType string, page int, limit int, byPage bool) ([]entities.Community, error) {
	tx := r.Database.WithContext(ctx)

	if byUser {
		communitiesByUser := make([]string, 0)

		if userFilterType == "accepted" {
			err := tx.Model(&entities.CommunityDetail{}).Select("community_id").Where("member_id = ?", userId).Where("role NOT IN ?", []string{"rejected", "pending"}).Find(&communitiesByUser).Error
			if err != nil {
				return nil, err
			}
		} else if userFilterType == "pending" {
			err := tx.Model(&entities.CommunityDetail{}).Select("community_id").Where("member_id = ?", userId).Where("role = ?", "pending").Find(&communitiesByUser).Error
			if err != nil {
				return nil, err
			}
		}

		tx = tx.Model(&entities.Community{})

		if byPage {
			tx = tx.Offset(limit * (page - 1)).Limit(limit)
		}

		tx = tx.Where("community_id IN ?", communitiesByUser)

		tx = tx.Where("status IN ?", communityType)

		if byCategories {
			tx = tx.Where("categories @> ?", pq.Array(categories))
		}

		if byTitle {
			tx = tx.Where(`EXISTS (SELECT 1 FROM REGEXP_SPLIT_TO_TABLE(LOWER(name), '\s+') AS token, REGEXP_SPLIT_TO_TABLE(LOWER(?), '\s+') AS token_title WHERE damerau_levenshtein(LOWER(token_title), token) < ?)`, title, 5)
		}

		tx = tx.Order("member_count DESC")

		var communities []entities.Community
		err := tx.Find(&communities).Error
		if err != nil {
			return nil, err
		}

		return communities, nil
	}

	tx = tx.Model(&entities.Community{})

	tx = tx.Offset(limit * (page - 1)).Limit(limit)

	tx = tx.Where("status IN ?", communityType)

	if byCategories {
		tx = tx.Where("categories @> ?", pq.Array(categories))
	}

	if byTitle {
		tx = tx.Where(`EXISTS (SELECT 1 FROM REGEXP_SPLIT_TO_TABLE(LOWER(name), '\s+') AS token, REGEXP_SPLIT_TO_TABLE(LOWER(?), '\s+') AS token_title WHERE damerau_levenshtein(LOWER(token_title), token) < ?)`, title, 3)
	}

	tx = tx.Order("member_count DESC")

	var communities []entities.Community
	err := tx.Find(&communities).Error
	if err != nil {
		return nil, err
	}

	return communities, nil
}

func (r *CommunityRepository) CreateCommunity(ctx context.Context, community entities.Community, communityDetail entities.CommunityDetail) error {
	tx := r.Database.WithContext(ctx).Begin()

	err := tx.Create(&community).Error
	if err != nil {
		tx.Rollback()
		return err
	}

	err = tx.Create(&communityDetail).Error
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (r *CommunityRepository) GetCommunityById(ctx context.Context, communityId string) (*entities.Community, error) {
	var community entities.Community

	err := r.Database.Where("community_id = ?", communityId).First(&community).Error
	if err != nil {
		return nil, err
	}

	return &community, nil
}

func (r *CommunityRepository) GetCommunityMembers(ctx context.Context, communityId string, memberType []string, page int, limit int) ([]entities.CommunityDetail, error) {
	communityDetails := make([]entities.CommunityDetail, 0)

	err := r.Database.Offset(limit*(page-1)).Limit(limit).Where("community_id = ?", communityId).Where("role IN ?", memberType).Order("member_id ASC").Find(&communityDetails).Error
	if err != nil {
		return nil, err
	}

	return communityDetails, nil
}

func (r *CommunityRepository) GetAllCommunityMembers(ctx context.Context, communityId string, memberType []string) ([]entities.CommunityDetail, error) {
	communityDetails := make([]entities.CommunityDetail, 0)

	err := r.Database.Where("community_id = ?", communityId).Where("role IN ?", memberType).Order("member_id ASC").Find(&communityDetails).Error
	if err != nil {
		return nil, err
	}

	return communityDetails, nil
}

func (r *CommunityRepository) JoinCommunity(ctx context.Context, communityId uuid.UUID, userId uuid.UUID) error {
	var det entities.CommunityDetail
	err := r.Database.Where("community_id = ?", communityId).Where("member_id = ?", userId).First(&det).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return r.Database.Create(&entities.CommunityDetail{
			CommunityId: communityId,
			MemberId:    userId,
		}).Error
	}

	return r.Database.Where("community_id = ?", communityId).Where("member_id = ?", userId).Update("role", "pending").Error
}

func (r *CommunityRepository) UpdateJoinRequest(ctx context.Context, communityId string, userId string, accepted bool) error {
	if accepted {
		tx := r.Database.WithContext(ctx).Begin()

		err := tx.Model(&entities.CommunityDetail{}).Where("community_id = ?", communityId).Where("member_id = ?", userId).Update("role", "member").Error
		if err != nil {
			tx.Rollback()
			return err
		}

		err = tx.Model(&entities.Community{}).Where("community_id = ?", communityId).Update("member_count", gorm.Expr("member_count + 1")).Error
		if err != nil {
			tx.Rollback()
			return err
		}

		return tx.Commit().Error
	} else {
		return r.Database.Model(&entities.CommunityDetail{}).Where("community_id = ?", communityId).Where("member_id = ?", userId).Update("role", "rejected").Error
	}
}

func (r *CommunityRepository) UpdateMemberRole(ctx context.Context, communityId string, userId string, promoted bool) error {
	if promoted {
		return r.Database.Model(&entities.CommunityDetail{}).Where("community_id = ?", communityId).Where("member_id = ?", userId).Update("role", "moderator").Error
	} else {
		return r.Database.Model(&entities.CommunityDetail{}).Where("community_id = ?", communityId).Where("member_id = ?", userId).Update("role", "member").Error
	}
}

func (r *CommunityRepository) HandleCommunityProposal(ctx context.Context, communityId string, accepted bool) error {
	if accepted {
		return r.Database.Model(&entities.Community{}).Where("community_id = ?", communityId).Update("status = ?", "accepted").Error
	} else {
		return r.Database.Model(&entities.Community{}).Where("community_id = ?", communityId).Update("status = ?", "rejected").Error
	}
}

func (r *CommunityRepository) GetCommunityByUserAndCommunity(ctx context.Context, communityId string, userId string) (*entities.CommunityDetail, error) {
	var c entities.CommunityDetail

	err := r.Database.Where("community_id = ?", communityId).Where("member_id = ?", userId).First(&c).Error
	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *CommunityRepository) CreateCommunityCategory(ctx context.Context, category entities.CommunityCategory) error {
	return r.Database.Create(&category).Error
}

func (r *CommunityRepository) UpdateCommunityCategory(ctx context.Context, categoryId int, categoryName string) error {
	return r.Database.Where("category_id = ?", categoryId).Update("category_name = ?", categoryName).Error
}

func (r *CommunityRepository) DeleteCommunityCategory(ctx context.Context, categoryId int) error {
	return r.Database.Where("category_id = ?", categoryId).Delete(&entities.CommunityCategory{}).Error
}

func (r *CommunityRepository) GetAllCategories(ctx context.Context) ([]entities.CommunityCategory, error) {
	cc := make([]entities.CommunityCategory, 0)

	err := r.Database.Find(&cc).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	return cc, nil
}
