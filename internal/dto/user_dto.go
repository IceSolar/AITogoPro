package dto

// MessageResponse represents a generic message response
type MessageResponse struct {
	Message string `json:"message"`
}

type (
	// RegisterRequest represents the payload for user registration
	RegisterRequest struct {
		Email           string `json:"email" validate:"required,email"`
		UserName        string `json:"username" validate:"required,min=3"`
		Password        string `json:"password" validate:"required,min=6,max=100"`
		PasswordConfirm string `json:"password_confirm" validate:"required,min=6,max=100,eqfield=Password"`
	}

	// RegisterResponse represents the result of user registration
	RegisterResponse struct {
		ID int64 `json:"id"`
	}
)

type (
	// LoginRequest represents the payload for user login
	LoginRequest struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required"`
	}
	// LoginResponse contains JWT and refresh token after successful login
	LoginResponse struct {
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}
)

type (
	// RefreshTokenRequest represents the payload for refreshing tokens
	RefreshTokenRequest struct {
		RefreshToken string `json:"refresh_token" validate:"required"`
	}
	// RefreshTokenResponse contains new JWT and refresh token
	RefreshTokenResponse struct {
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}
)
