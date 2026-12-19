package presenters

type ResetPasswordPage struct {
	Reset *ResetCredentials `json:"reset"`
}

func (ResetPasswordPage) Component() string { return "auth/ResetPassword" }

type ResetCredentials struct {
	Token string `json:"token"`
	Email string `json:"email"`
}
