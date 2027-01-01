package brand

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrBrandNotFound = errors.New("Brand not found")
var ErrBrandInUse = errors.New("Brand is being used by products")

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) FindAll(ctx context.Context, limit int, offset int) ([]Brand, error) {
	query := `SELECT id, code, name, is_active, created_at, updated_at FROM brands ORDER BY created_at DESC LIMIT $1 OFFSET $2`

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
			&b.IsActive,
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
	query := `SELECT id, code, is_active name FROM brands WHERE id = $1`

	var b Brand

	err := r.db.QueryRow(ctx, query, id).Scan(
		&b.ID,
		&b.Kode,
		&b.Name,
		&b.IsActive,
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

func (r *Repository) Update(ctx context.Context, id string, req UpdateBrandRequest) (*Brand, error) {
	query := `UPDATE brands SET code = $1, name = $2, updated_at = now() WHERE id = $3 RETURNING id, code, name`

	var b Brand

	err := r.db.QueryRow(
		ctx,
		query,
		req.Kode,
		req.Name,
		id,
	).Scan(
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

func (r *Repository) IsUsed(ctx context.Context, id string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM products WHERE brand_id = $1)`

	var used bool

	err := r.db.QueryRow(ctx, query, id).Scan(&used)

	return used, err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	query := `UPDATE brands SET is_active = FALSE, updated_at = NOW() WHERE id=$1::uuid`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrBrandNotFound
	}

	return err
}
