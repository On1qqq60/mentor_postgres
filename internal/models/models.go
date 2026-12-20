package models

import (
	"time"

	"github.com/google/uuid"
)

type URL struct {
	ID        uuid.UUID  `json:"id"`
	InputURL  string     `json:"input_url"`
	ShortCode string     `json:"short_code"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

type CreateReqDTO struct {
	InputURL string `json:"input_url"`
	Alias    string `json:"alias"`
}

type CreateResDTO struct {
	ID        uuid.UUID `json:"id"`
	InputURL  string    `json:"input_url"`
	ShortCode string    `json:"short_code"`
	CreatedAt time.Time `json:"created_at"`
}

type UpdateReqDTO struct {
	InputURL string `json:"input_url"`
	Alias    string `json:"alias"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
