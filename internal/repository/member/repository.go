package member

import (
	"context"
	"time"

	"go-tweets/internal/model"
	memberModel "go-tweets/internal/model/member"

	"gorm.io/gorm"
)

type IMemberRepository interface {
	GetByCellphone(ctx context.Context, cellphone string) (*memberModel.Member, error)
	Create(ctx context.Context, m *memberModel.Member) error
	GetByID(ctx context.Context, id int64) (*memberModel.Member, error)
	GetRefreshToken(ctx context.Context, userId int64, now time.Time) (*model.RefreshTokenModel, error)
	StoreRefreshToken(ctx context.Context, rt *model.RefreshTokenModel) error
	DeleteRefreshTokenByUserId(ctx context.Context, userId int64) error
}

type memberRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) IMemberRepository {
	return &memberRepository{db: db}
}

func (r *memberRepository) GetByCellphone(ctx context.Context, cellphone string) (*memberModel.Member, error) {
	var result memberModel.Member
	err := r.db.WithContext(ctx).Where("cellphone = ?", cellphone).First(&result).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &result, nil
}

func (r *memberRepository) Create(ctx context.Context, m *memberModel.Member) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *memberRepository) GetByID(ctx context.Context, id int64) (*memberModel.Member, error) {
	var result memberModel.Member
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&result).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &result, nil
}

func (r *memberRepository) GetRefreshToken(ctx context.Context, userId int64, now time.Time) (*model.RefreshTokenModel, error) {
	var result model.RefreshTokenModel
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND expired_at >= ?", userId, now).
		First(&result).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &result, nil
}

func (r *memberRepository) StoreRefreshToken(ctx context.Context, rt *model.RefreshTokenModel) error {
	return r.db.WithContext(ctx).Table("refresh_tokens").Create(rt).Error
}

func (r *memberRepository) DeleteRefreshTokenByUserId(ctx context.Context, userId int64) error {
	return r.db.WithContext(ctx).Table("refresh_tokens").Where("user_id = ?", userId).Delete(nil).Error
}
