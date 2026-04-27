package models

import "time"

type User struct {
	ID       string
	Login    string
	PassHash string
}

type Order struct {
	ID        string
	UserID    string
	Status    string
	CreatedAt time.Time
}
