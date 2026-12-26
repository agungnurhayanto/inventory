package product

import (
	"context"
	"errors"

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

func (r *Repository) FindAll(ctx context.Context, limit int, offset int) ([]Product, error) {
	query := `SELECT id, code, name, brand_id, unit_id, category_id, description, is_active, created_at, updated_at FROM products ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(ctx, query, limit, offset)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var products []Product

	for rows.Next() {
		var p Product

		err := rows.Scan(
			&p.ID,
			&p.Code,
			&p.Name,
			&p.BrandID,
			&p.UnitID,
			&p.CategoryID,
			&p.Description,
			&p.IsActive,
			&p.CreatedAt,
			&p.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		products = append(products, p)

	}

	if err := rows.Err(); err != nil {

		return nil, err
	}

	return products, nil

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
