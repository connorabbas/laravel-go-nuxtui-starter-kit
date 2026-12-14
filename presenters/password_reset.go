package presenters

type ResetPasswordPage struct {
	Reset *ResetCredentials `json:"reset"`
}

type ResetCredentials struct {
	Token string `json:"token"`
	Email string `json:"email"`
}
