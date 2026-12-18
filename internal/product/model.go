package model

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID          uuid.UUID `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	BrandID     uuid.UUID `json:"brand_id"`
	UnitID      uuid.UUID `json:"unit_id"`
	CategoryID  uuid.UUID `json:"category_id"`
	Description *string   `json:"description"`
	IsActive    *bool     `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
