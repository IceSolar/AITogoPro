package dto

type (
	RegisterRequest struct {
		Email           string `json:"email" validate:"required,email"`
		UserName        string `json:"username" validate:"required,min=3"`
		Password        string `json:"password" validate:"required,min=6,max=100"`
		PasswordConfirm string `json:"password_confirm" validate:"required,min=6,max=100,eqfield=Password"`
	}

	RegisterResponse struct {
		ID int64 `json:"id"`
	}
)

type (
	LoginRequest struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required"`
	}
	LoginResponse struct {
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}
)

type (
	RefreshTokenRequest struct {
		RefreshToken string `json:"refresh_token" validate:"required"`
	}
	RefreshTokenResponse struct {
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}
)
