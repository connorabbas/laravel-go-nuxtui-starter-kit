package presenters

type VerifyEmailPage struct {
	Email string `json:"email"`
}

func (VerifyEmailPage) Component() string { return "auth/VerifyEmail" }
