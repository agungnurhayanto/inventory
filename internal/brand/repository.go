package brand

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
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

func (r *Repository) FindByID(ctx context.Context, id string) (*Brand, error) {
	query := `SELECT id, code, name FROM brands WHERE id = $1`

	var b Brand

	err := r.db.QueryRow(ctx, query, id).Scan(
		&b.ID,
		&b.Kode,
		&b.Name,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBrandNotFound
		}

		return nil, err
	}

	return &b, nil
}

func (r *Repository) Create(ctx context.Context, req CreateBrandRequest) (*Brand, error) {
	query := `INSERT INTO brands(code, name) VALUES($1, $2) RETURNING id, code, name`

	var b Brand

	err := r.db.QueryRow(
		ctx,
		query,
		req.Kode,
		req.Name,
	).Scan(
		&b.ID,
		&b.Kode,
		&b.Name,
	)

	if err != nil {
		return nil, err
	}

	return &b, nil
}
