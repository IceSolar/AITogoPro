package user

import (
	"context"
	"errors"
	"fmt"
	"go-tweets/internal/dto"
	"go-tweets/internal/model"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func (s *userService) Register(ctx context.Context, req *dto.RegisterRequest) (int64, int, error) {
	// 检查用户是否已存在
	userExit, err := s.userRepo.GetUserByEmailOrUserName(ctx, req.Email, req.UserName)
	fmt.Println("userExit", userExit, err)
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}
	if userExit != nil {
		return 0, http.StatusBadRequest, errors.New("user already exists")
	}

	// hash密码
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}
	// 创建用户
	timeNow := time.Now()
	userModel := &model.UserModel{
		Email:     req.Email,
		UserName:  req.UserName,
		Password:  string(passwordHash),
		CreatedAt: timeNow,
		UpdatedAt: timeNow,
	}

	userId, err := s.userRepo.CreateUser(ctx, userModel)
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}

	return userId, http.StatusCreated, nil
}
