package member

import (
	"context"
	"errors"
	"go-tweets/internal/config"
	"go-tweets/internal/dto"
	"go-tweets/internal/model"
	memberModel "go-tweets/internal/model/member"
	repo "go-tweets/internal/repository/member"
	"go-tweets/pkg/jwt"
	"go-tweets/pkg/refreshtoken"
	"go-tweets/pkg/snowflake"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type IMemberService interface {
	Register(ctx context.Context, req *dto.MemberRegisterRequest) (int64, int, error)
	Login(ctx context.Context, req *dto.MemberLoginRequest) (string, string, int, error)
	RefreshToken(ctx context.Context, req *dto.RefreshTokenRequest, userId int64) (string, string, int, error)
}

type memberService struct {
	cfg        *config.Config
	memberRepo repo.IMemberRepository
}

func NewService(cfg *config.Config, memberRepo repo.IMemberRepository) IMemberService {
	return &memberService{
		cfg:        cfg,
		memberRepo: memberRepo,
	}
}

func (s *memberService) Register(ctx context.Context, req *dto.MemberRegisterRequest) (int64, int, error) {
	exist, err := s.memberRepo.GetByCellphone(ctx, req.Cellphone)
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}
	if exist != nil {
		return 0, http.StatusBadRequest, errors.New("cellphone already registered")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}

	id := snowflake.GenerateID()
	now := time.Now()
	m := &memberModel.Member{
		ID:        id,
		Cellphone: req.Cellphone,
		Name:      req.Name,
		Password:  string(passwordHash),
		Enabled:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.memberRepo.Create(ctx, m); err != nil {
		return 0, http.StatusInternalServerError, err
	}

	return id, http.StatusCreated, nil
}

func (s *memberService) Login(ctx context.Context, req *dto.MemberLoginRequest) (string, string, int, error) {
	m, err := s.memberRepo.GetByCellphone(ctx, req.Cellphone)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}
	if m == nil {
		return "", "", http.StatusUnauthorized, errors.New("wrong cellphone or password")
	}
	if m.Enabled != 1 || m.Destroy != 0 {
		return "", "", http.StatusForbidden, errors.New("account disabled")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(m.Password), []byte(req.Password)); err != nil {
		return "", "", http.StatusUnauthorized, errors.New("wrong cellphone or password")
	}

	token, err := jwt.GenerateToken(m.ID, m.Cellphone, s.cfg.SecretJwtKey)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	now := time.Now()
	existingRT, err := s.memberRepo.GetRefreshToken(ctx, m.ID, now)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}
	if existingRT != nil {
		return token, existingRT.RefreshToken, http.StatusOK, nil
	}

	refreshToken, err := refreshtoken.GenerateRefreshToken()
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	err = s.memberRepo.StoreRefreshToken(ctx, &model.RefreshTokenModel{
		UserID:       m.ID,
		RefreshToken: refreshToken,
		CreatedAt:    now,
		UpdatedAt:    now,
		ExpiredAt:    now.Add(time.Hour * 24 * 7),
	})
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	return token, refreshToken, http.StatusOK, nil
}

func (s *memberService) RefreshToken(ctx context.Context, req *dto.RefreshTokenRequest, userId int64) (string, string, int, error) {
	m, err := s.memberRepo.GetByID(ctx, userId)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}
	if m == nil {
		return "", "", http.StatusNotFound, errors.New("member not found")
	}

	existingRT, err := s.memberRepo.GetRefreshToken(ctx, userId, time.Now())
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}
	if existingRT == nil {
		return "", "", http.StatusUnauthorized, errors.New("refresh token expired")
	}
	if req.RefreshToken != existingRT.RefreshToken {
		return "", "", http.StatusUnauthorized, errors.New("invalid refresh token")
	}

	token, err := jwt.GenerateToken(m.ID, m.Cellphone, s.cfg.SecretJwtKey)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	_ = s.memberRepo.DeleteRefreshTokenByUserId(ctx, userId)

	newRefreshToken, err := refreshtoken.GenerateRefreshToken()
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	now := time.Now()
	err = s.memberRepo.StoreRefreshToken(ctx, &model.RefreshTokenModel{
		UserID:       userId,
		RefreshToken: newRefreshToken,
		CreatedAt:    now,
		UpdatedAt:    now,
		ExpiredAt:    now.Add(time.Hour * 24 * 7),
	})
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	return token, newRefreshToken, http.StatusOK, nil
}
