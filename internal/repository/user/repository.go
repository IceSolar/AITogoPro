package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"go-tweets/internal/model"
	"time"
)

type IUserRepository interface {
	GetUserByEmailOrUserName(ctx context.Context, email, userName string) (*model.UserModel, error)
	CreateUser(ctx context.Context, user *model.UserModel) (int64, error)
	GetRefreshToken(ctx context.Context, userId int64, now time.Time) (*model.RefreshTokenModel, error)
	StoreRefreshToken(ctx context.Context, model *model.RefreshTokenModel) error
	GetUserById(ctx context.Context, userId int64) (*model.UserModel, error)
	DeleteRefreshTokenByUserId(ctx context.Context, userId int64) error
}

type userRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) IUserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) GetUserByEmailOrUserName(ctx context.Context, email, userName string) (*model.UserModel, error) {
	query := `
		SELECT id, email, username, password, created_at, updated_at
		FROM users
		WHERE email = ? 
		OR username = ?
	`
	row := r.db.QueryRowContext(ctx, query, email, userName)
	var result model.UserModel
	err := row.Scan(&result.ID, &result.Email, &result.UserName, &result.Password, &result.CreatedAt, &result.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &result, nil
}

func (r *userRepository) CreateUser(ctx context.Context, user *model.UserModel) (int64, error) {
	query := `
		INSERT INTO users (email, username, password, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`
	fmt.Println("创建--->")

	result, err := r.db.ExecContext(ctx, query, user.Email, user.UserName, user.Password, user.CreatedAt, user.UpdatedAt)
	fmt.Println("打印result", result)
	if err != nil {
		return 0, err
	}
	id, _ := result.LastInsertId()
	// if err != nil {
	// 	return 0, err
	// }
	return id, nil
}

func (r *userRepository) GetRefreshToken(ctx context.Context, userId int64, now time.Time) (*model.RefreshTokenModel, error) {
	query := `
		SELECT id, user_id, refresh_token, expired_at
		FROM refresh_tokens
		WHERE user_id = ?
		AND expired_at >= ?
	`
	row := r.db.QueryRowContext(ctx, query, userId, now)
	var result model.RefreshTokenModel
	err := row.Scan(&result.ID, &result.UserID, &result.RefreshToken, &result.ExpiredAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &result, nil
}

func (r *userRepository) StoreRefreshToken(ctx context.Context, model *model.RefreshTokenModel) error {
	query := `
		INSERT INTO refresh_tokens (user_id, refresh_token, expired_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query, model.UserID, model.RefreshToken, model.ExpiredAt, model.CreatedAt, model.UpdatedAt)
	return err
}

func (r *userRepository) GetUserById(ctx context.Context, userId int64) (*model.UserModel, error) {
	query := `
		SELECT id, email, username, created_at, updated_at
		FROM users
		WHERE id = ?
	`
	row := r.db.QueryRowContext(ctx, query, userId)
	var result model.UserModel
	err := row.Scan(&result.ID, &result.Email, &result.UserName, &result.CreatedAt, &result.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &result, nil
}

func (r *userRepository) DeleteRefreshTokenByUserId(ctx context.Context, userId int64) error {
	query := `
		DELETE FROM refresh_tokens
		WHERE user_id = ?
	`
	rt, err := r.db.ExecContext(ctx, query, userId)
	if err != nil {
		return err
	}
	rowAffected, err := rt.RowsAffected()
	if err != nil {
		return err
	}
	if rowAffected == 0 {
		return errors.New("nothing to delete")
	}
	return nil
}
