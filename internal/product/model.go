package product

import (
	"inventory/internal/brand"
	"inventory/internal/category"
	"inventory/internal/unit"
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

type ProductDetail struct {
	ID          uuid.UUID          `json:"id"`
	Code        string             `json:"code"`
	Name        string             `json:"name"`
	BrandID     uuid.UUID          `json:"brand_id"`
	Brand       *brand.Brand       `json:"brand,omitempty"`
	UnitID      uuid.UUID          `json:"unit_id"`
	Unit        *unit.Unit         `json:"unit,omitempty"`
	CategoryID  uuid.UUID          `json:"category_id"`
	Category    *category.Category `json:"category,omitempty"`
	Description *string            `json:"description"`
	IsActive    *bool              `json:"is_active"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

type CreateProductRequest struct {
	Code        string    `json:"code" validate:"required,min=3,max=100"`
	Name        string    `json:"name" validate:"required,min=3,max=1000"`
	BrandID     uuid.UUID `json:"brand_id" validate:"required"`
	UnitID      uuid.UUID `json:"unit_id" validate:"required"`
	CategoryID  uuid.UUID `json:"category_id" validate:"required"`
	Description string    `json:"description"`
}

type UpdateProductRequest struct {
	Code        string    `json:"code" validate:"required,min=3,max=100"`
	Name        string    `json:"name" validate:"required,min=3,max=1000"`
	BrandID     uuid.UUID `json:"brand_id" validate:"required"`
	UnitID      uuid.UUID `json:"unit_id" validate:"required"`
	CategoryID  uuid.UUID `json:"category_id" validate:"required"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
}
