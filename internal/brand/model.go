package brand

import (
	"time"

	"github.com/google/uuid"
)

type Brand struct {
	ID        uuid.UUID `json: "id"`
	Kode      string    `json: "code"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateBrandRequest struct {
	Kode string `json:"code" validate:"required,min=3,max=100"`
	Name string `json:"name" validate:"required,min=3,max=1000"`
}

type UpdateBrandRequest struct {
	ID   uuid.UUID `json: "id"`
	Kode string    `json:"code" validate:"required,min=3,max=100"`
	Name string    `json:"name" validate:"required,min=3,max=1000"`
}
