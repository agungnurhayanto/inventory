package product

import (
	"context"
	"errors"
	"inventory/internal/brand"
	"inventory/internal/category"
	"inventory/internal/unit"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrProductNotFound = errors.New("Product not found")

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(
	ctx context.Context,
	req CreateProductRequest,
) (*Product, error) {

	query := `
        INSERT INTO products (
            code,
            name,
            brand_id,
            unit_id,
            category_id,
            description
        )
        SELECT
            $1, $2, b.id, u.id, c.id, $6
        FROM brands b
        JOIN units u
            ON u.id = $4
            AND u.is_active = true
        JOIN categories c
            ON c.id = $5
            AND c.is_active = true
        WHERE b.id = $3
        AND b.is_active = true
        RETURNING
            id,
            code,
            name,
            brand_id,
            unit_id,
            category_id,
            description,
            created_at,
            updated_at
    `

	var p Product

	err := r.db.QueryRow(
		ctx,
		query,
		req.Code,
		req.Name,
		req.BrandID,
		req.UnitID,
		req.CategoryID,
		req.Description,
	).Scan(
		&p.ID,
		&p.Code,
		&p.Name,
		&p.BrandID,
		&p.UnitID,
		&p.CategoryID,
		&p.Description,
		&p.CreatedAt,
		&p.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductNotFound
		}

		return nil, err
	}

	return &p, nil
}

func (r *Repository) FindAll(ctx context.Context, limit int, offset int) ([]ProductDetail, error) {
	query := `SELECT p.id, p.code, p.name, p.brand_id, p.unit_id, p.category_id, p.description, p.is_active, p.created_at,p.updated_at, 

	b.id, b.code, b.name,b.is_active, b.created_at, b.updated_at, 
	u.id, u.code, u.name,u.is_active, u.created_at, u.updated_at,
	c.id, c.code, c.name,c.description, c.is_active, c.created_at, c.updated_at

	FROM products p 
	LEFT JOIN brands b ON b.id = p.brand_id 
	LEFT JOIN units u ON u.id = p.unit_id
	LEFT JOIN categories c ON c.id = p.category_id  

	ORDER BY p.created_at DESC 
	LIMIT $1 OFFSET $2 `

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	products := make([]ProductDetail, 0)

	for rows.Next() {
		var p ProductDetail
		var (
			bID        *uuid.UUID
			bCode      *string
			bName      *string
			bActive    *bool
			bCreatedAt *time.Time
			bUpdatedAt *time.Time

			uID        *uuid.UUID
			uCode      *string
			uName      *string
			uActive    *bool
			uCreatedAt *time.Time
			uUpdatedAt *time.Time

			cID        *uuid.UUID
			cCode      *string
			cName      *string
			cDeskripsi *string
			cActive    *bool
			cCreatedAt *time.Time
			cUpdatedAt *time.Time
		)

		err := rows.Scan(
			&p.ID, &p.Code, &p.Name, &p.BrandID, &p.UnitID, &p.CategoryID,
			&p.Description, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,

			&bID, &bCode, &bName, &bActive, &bCreatedAt, &bUpdatedAt,
			&uID, &uCode, &uName, &uActive, &uCreatedAt, &uUpdatedAt,
			&cID, &cCode, &cName, &cDeskripsi, &cActive, &cCreatedAt, &cUpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		if bID != nil {
			p.Brand = &brand.Brand{
				ID:        *bID,
				Kode:      derefString(bCode),
				Name:      derefString(bName),
				IsActive:  derefBool(bActive),
				CreatedAt: derefTime(bCreatedAt),
				UpdatedAt: derefTime(bUpdatedAt),
			}
		}

		if uID != nil {
			p.Unit = &unit.Unit{
				ID:        *uID,
				Kode:      derefString(uCode),
				Name:      derefString(uName),
				IsActive:  derefBool(uActive),
				CreatedAt: derefTime(uCreatedAt),
				UpdatedAt: derefTime(uUpdatedAt),
			}
		}

		if cID != nil {
			p.Category = &category.Category{
				ID:        *cID,
				Kode:      derefString(cCode),
				Name:      derefString(cName),
				Deskripsi: derefString(cName),
				IsActive:  derefBool(cActive),
				CreatedAt: derefTime(cCreatedAt),
				UpdatedAt: derefTime(cUpdatedAt),
			}
		}

		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *Repository) FindByID(ctx context.Context, id string) (*ProductDetail, error) {
	query := `SELECT p.id, p.code, p.name, p.brand_id, p.unit_id, p.category_id, p.description, p.is_active, p.created_at,p.updated_at, 

	b.id, b.code, b.name,b.is_active, b.created_at, b.updated_at, 
	u.id, u.code, u.name,u.is_active, u.created_at, u.updated_at,
	c.id, c.code, c.name,c.description, c.is_active, c.created_at, c.updated_at

	FROM products p 
	LEFT JOIN brands b ON b.id = p.brand_id 
	LEFT JOIN units u ON u.id = p.unit_id
	LEFT JOIN categories c ON c.id = p.category_id  
    WHERE p.id = $1
	ORDER BY p.created_at DESC`

	var p ProductDetail
	var (
		bID        *uuid.UUID
		bCode      *string
		bName      *string
		bActive    *bool
		bCreatedAt *time.Time
		bUpdatedAt *time.Time

		uID        *uuid.UUID
		uCode      *string
		uName      *string
		uActive    *bool
		uCreatedAt *time.Time
		uUpdatedAt *time.Time

		cID        *uuid.UUID
		cCode      *string
		cName      *string
		cDeskripsi *string
		cActive    *bool
		cCreatedAt *time.Time
		cUpdatedAt *time.Time
	)

	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.Code, &p.Name, &p.BrandID, &p.UnitID, &p.CategoryID,
		&p.Description, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,

		&bID, &bCode, &bName, &bActive, &bCreatedAt, &bUpdatedAt,
		&uID, &uCode, &uName, &uActive, &uCreatedAt, &uUpdatedAt,
		&cID, &cCode, &cName, &cDeskripsi, &cActive, &cCreatedAt, &cUpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	if bID != nil {
		p.Brand = &brand.Brand{
			ID:        *bID,
			Kode:      derefString(bCode),
			Name:      derefString(bName),
			IsActive:  derefBool(bActive),
			CreatedAt: derefTime(bCreatedAt),
			UpdatedAt: derefTime(bUpdatedAt),
		}
	}

	if uID != nil {
		p.Unit = &unit.Unit{
			ID:        *uID,
			Kode:      derefString(uCode),
			Name:      derefString(uName),
			IsActive:  derefBool(uActive),
			CreatedAt: derefTime(uCreatedAt),
			UpdatedAt: derefTime(uUpdatedAt),
		}
	}

	if cID != nil {
		p.Category = &category.Category{
			ID:        *cID,
			Kode:      derefString(cCode),
			Name:      derefString(cName),
			Deskripsi: derefString(cName),
			IsActive:  derefBool(cActive),
			CreatedAt: derefTime(cCreatedAt),
			UpdatedAt: derefTime(cUpdatedAt),
		}
	}

	return &p, nil
}

func (r *Repository) Update(ctx context.Context, id string, req UpdateProductRequest) (*ProductDetail, error) {

	query := `
		UPDATE products SET
			code = $1,
			name = $2,
			brand_id = $3,
			unit_id = $4,
			category_id = $5,
			description = $6,
			is_active = $7,
			updated_at = NOW()
		WHERE id = $8
	`

	result, err := r.db.Exec(ctx, query,
		req.Code,
		req.Name,
		req.BrandID,
		req.UnitID,
		req.CategoryID,
		req.Description,
		req.IsActive,
		id,
	)

	if err != nil {
		return nil, err
	}

	if result.RowsAffected() == 0 {
		return nil, ErrProductNotFound
	}

	return r.FindByID(ctx, id)
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	query := `UPDATE products SET is_active = FALSE, updated_at = NOW() WHERE id=$1::uuid`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrProductNotFound
	}

	return err
}
