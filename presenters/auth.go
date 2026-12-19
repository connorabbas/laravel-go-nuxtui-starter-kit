package presenters

type AuthProps struct {
	User *UserSummary `json:"user"`
}

type UserSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
