package user

import "time"

type GetMeResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"firstName"`
	LastName  string    `json:"lastName"`
	CreatedAt time.Time `json:"createdAt"`
}

type GetPoemResponse struct {
	Poem string `json:"poem"`
}
