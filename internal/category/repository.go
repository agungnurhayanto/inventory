package category

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) FindAll(ctx context.Context, limit int, offset int) ([]Category, error) {

	query := `SELECT id, code, name, description, created_at, updated_at FROM categories ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var categories []Category

	for rows.Next() {

		var c Category

		err := rows.Scan(
			&c.ID,
			&c.Kode,
			&c.Name,
			&c.Deskripsi,
			&c.CreatedAt,
			&c.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		categories = append(categories, c)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}

func (r *Repository) Create(ctx context.Context, req CreateCategoryRequest) (*Category, error) {

	query := `INSERT INTO categories(code, name, description) VALUES($1, $2, $3) RETURNING id, code, name, description, created_at, updated_at`

	var c Category

	err := r.db.QueryRow(
		ctx,
		query,
		req.Kode,
		req.Name,
		req.Deskripsi,
	).Scan(
		&c.ID,
		&c.Kode,
		&c.Name,
		&c.Deskripsi,
		&c.CreatedAt,
		&c.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &c, nil

}
