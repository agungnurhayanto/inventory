package brand

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrBrandNotFound = errors.New("Brand not found")

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) FindAll(ctx context.Context, limit int, offset int) ([]Brand, error) {
	query := `SELECT id, code, name, created_at, updated_at FROM brands ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(ctx, query, limit, offset)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var brands []Brand

	for rows.Next() {
		var b Brand

		err := rows.Scan(
			&b.ID,
			&b.Kode,
			&b.Name,
			&b.CreatedAt,
			&b.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		brands = append(brands, b)

	}

	if err := rows.Err(); err != nil {

		return nil, err
	}

	return brands, nil

}
