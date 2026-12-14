package presenters

// ErrorPage mirrors the props supplied by inertia.Middleware.ErrorPage.
type ErrorPage struct {
	Error PageError `json:"error"`
}

type PageError struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}
