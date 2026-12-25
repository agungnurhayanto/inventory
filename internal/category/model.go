package category

import (
	"time"

	"github.com/google/uuid"
)

type Category struct {
	ID        uuid.UUID `json: "id"`
	Kode      string    `json: "code"`
	Name      string    `json:"name"`
	Deskripsi string    `json:"description"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateCategoryRequest struct {
	Kode      string `json:"code" validate:"required,min=3,max=100"`
	Name      string `json:"name" validate:"required,min=3,max=1000"`
	Deskripsi string `json:"description" validate:"required,min=3,max=1000"`
}

type UpdateCategoryRequest struct {
	ID        uuid.UUID `json: "id"`
	Kode      string    `json:"code" validate:"required,min=3,max=100"`
	Name      string    `json:"name" validate:"required,min=3,max=1000"`
	Deskripsi string    `json:"description" validate:"required,min=3,max=1000"`
}
