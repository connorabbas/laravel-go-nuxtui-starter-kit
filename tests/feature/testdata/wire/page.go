package wire

import "time"

type Page struct {
	ID       string    `json:"id"`
	Title    string    `json:"heading"`
	Recorded time.Time `json:"recordedAt"`
	Hidden   string    `json:"-"`
	Optional string    `json:"optional,omitzero"`
	Nullable *string   `json:"nullable"`
}

func (Page) Component() string { return "Welcome" }
