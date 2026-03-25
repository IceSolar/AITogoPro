package user

import (
	"context"
	"errors"
	"go-tweets/internal/config"
	"go-tweets/internal/dto"
	"go-tweets/internal/model"
	"go-tweets/internal/repository/user"
	"go-tweets/pkg/jwt"
	"go-tweets/pkg/refreshtoken"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type IUserService interface {
	Register(ctx context.Context, req *dto.RegisterRequest) (int64, int, error)
	Login(ctx context.Context, req *dto.LoginRequest) (string, string, int, error)
	RefreshToken(ctx context.Context, req *dto.RefreshTokenRequest, userId int64) (string, string, int, error)
}

type userService struct {
	cfg      *config.Config
	userRepo user.IUserRepository
}

func NewService(cfg *config.Config, userRepo user.IUserRepository) IUserService {
	return &userService{
		cfg:      cfg,
		userRepo: userRepo,
	}
}

// RefreshToken implements [IUserService].
func (s *userService) RefreshToken(ctx context.Context, req *dto.RefreshTokenRequest, userId int64) (string, string, int, error) {
	//check user exists
	userExist, err := s.userRepo.GetUserById(ctx, userId)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}
	if userExist == nil {
		return "", "", http.StatusNotFound, errors.New("user not found")
	}

	refreshTokenExists, err := s.userRepo.GetRefreshToken(ctx, userId, time.Now())
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}
	if refreshTokenExists == nil {
		return "", "", http.StatusUnauthorized, errors.New("refresh token was expired")
	}

	if req.RefreshToken != refreshTokenExists.RefreshToken {
		return "", "", http.StatusUnauthorized, errors.New("refresh token not found")
	}
	// generate new token
	token, err := jwt.GenerateToken(userId, userExist.UserName, s.cfg.SecretJwtKey)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	err = s.userRepo.DeleteRefreshTokenByUserId(ctx, userId)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	refreshToken, err := refreshtoken.GenerateRefreshToken()
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	now := time.Now()
	err = s.userRepo.StoreRefreshToken(ctx, &model.RefreshTokenModel{
		UserID:       userId,
		RefreshToken: refreshToken,
		CreatedAt:    now,
		UpdatedAt:    now,
		ExpiredAt:    time.Now().Add(time.Hour * 24 * 7),
	})
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	return token, refreshToken, http.StatusOK, nil
}

func (s *userService) Login(ctx context.Context, req *dto.LoginRequest) (string, string, int, error) {
	// 检查用户是否存在
	userExits, err := s.userRepo.GetUserByEmailOrUserName(ctx, req.Email, "")
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}
	if userExits == nil {
		return "", "", http.StatusNotFound, errors.New("wrong email or password")
	}
	// 检查密码是否正确
	if err := bcrypt.CompareHashAndPassword([]byte(userExits.Password), []byte(req.Password)); err != nil {
		return "", "", http.StatusNotFound, errors.New("wrong email or password")
	}
	token, err := jwt.GenerateToken(userExits.ID, userExits.UserName, s.cfg.SecretJwtKey)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	now := time.Now()
	refreshTokenExit, err := s.userRepo.GetRefreshToken(ctx, userExits.ID, now)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}
	if refreshTokenExit != nil {
		return token, refreshTokenExit.RefreshToken, http.StatusOK, nil
	}

	//generate & save refresh token
	refreshToken, err := refreshtoken.GenerateRefreshToken()
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}
	err = s.userRepo.StoreRefreshToken(ctx, &model.RefreshTokenModel{
		UserID:       userExits.ID,
		RefreshToken: refreshToken,
		CreatedAt:    now,
		UpdatedAt:    now,
		ExpiredAt:    time.Now().Add(time.Hour * 24 * 7),
	})
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	return token, refreshToken, http.StatusOK, nil

}
