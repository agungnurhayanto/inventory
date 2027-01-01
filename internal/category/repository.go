package category

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrCategoryNotFound = errors.New("category not found")
var ErrCategoryInUse = errors.New("category is being used by products")

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) FindAll(ctx context.Context, limit int, offset int) ([]Category, error) {

	query := `SELECT id, code, name, description,is_active, created_at, updated_at FROM categories ORDER BY created_at DESC LIMIT $1 OFFSET $2`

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
			&c.IsActive,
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

	query := `INSERT INTO categories(code, name, description) VALUES($1, $2, $3) RETURNING id, code, name, description, created_at, updated_at, is_active`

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

func (r *Repository) Update(ctx context.Context, id string, req UpdateCategoryRequest) (*Category, error) {

	query := `UPDATE categories SET code = $1, name = $2, description = $3, updated_at = now() WHERE id = $4 RETURNING id, code, name, description`

	var c Category

	err := r.db.QueryRow(
		ctx,
		query,
		req.Kode,
		req.Name,
		req.Deskripsi,
		id,
	).Scan(
		&c.ID,
		&c.Kode,
		&c.Name,
		&c.Deskripsi,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCategoryNotFound
		}

		return nil, err
	}

	return &c, nil

}

func (r *Repository) FindByID(ctx context.Context, id string) (*Category, error) {
	query := `SELECT id, code, name, description, is_active FROM categories WHERE id = $1`

	var c Category

	err := r.db.QueryRow(ctx, query, id).Scan(
		&c.ID,
		&c.Kode,
		&c.Name,
		&c.Deskripsi,
		&c.IsActive,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCategoryNotFound
		}

		return nil, err
	}

	return &c, nil
}

func (r *Repository) IsUsed(ctx context.Context, id string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM products WHERE category_id = $1)`

	var used bool

	err := r.db.QueryRow(ctx, query, id).Scan(&used)

	return used, err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	query := `UPDATE categories SET is_active = FALSE, updated_at = NOW() WHERE id=$1::uuid`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrCategoryNotFound
	}

	return err
}
