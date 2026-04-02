package dto

type (
	MemberRegisterRequest struct {
		Cellphone       string `json:"cellphone" validate:"required,len=11"`
		Password        string `json:"password" validate:"required,min=6,max=100"`
		PasswordConfirm string `json:"password_confirm" validate:"required,eqfield=Password"`
		Name            string `json:"name" validate:"max=30"`
	}

	MemberRegisterResponse struct {
		ID int64 `json:"id"`
	}
)

type (
	MemberLoginRequest struct {
		Cellphone string `json:"cellphone" validate:"required,len=11"`
		Password  string `json:"password" validate:"required"`
	}

	MemberLoginResponse struct {
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}
)
