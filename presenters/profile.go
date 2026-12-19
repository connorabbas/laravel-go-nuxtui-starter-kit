package presenters

type ProfilePage struct {
	Name          string `json:"name"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"emailVerified"`
}

func (ProfilePage) Component() string { return "settings/profile/Edit" }
