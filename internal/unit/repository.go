package unit

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrUnitNotFound = errors.New("Unit not found")
var ErrUnitInUse = errors.New("unit is being used by products")

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) FindAll(ctx context.Context, limit int, offset int) ([]Unit, error) {

	query := `SELECT id, code, name, is_active FROM units ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var units []Unit

	for rows.Next() {
		var u Unit

		err := rows.Scan(
			&u.ID,
			&u.Name,
			&u.Kode,
			&u.IsActive,
		)

		if err != nil {
			return nil, err

		}

		units = append(units, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return units, nil

}

func (r *Repository) FindById(ctx context.Context, id string) (*Unit, error) {
	query := `SELECT id, code, name, is_active FROM units WHERE id=  $1`

	var u Unit

	err := r.db.QueryRow(ctx, query, id).Scan(
		&u.ID,
		&u.Kode,
		&u.Name,
		&u.IsActive,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUnitNotFound
		}

		return nil, err
	}

	return &u, nil

}

func (r *Repository) Create(ctx context.Context, req CreateUnitRequest) (*Unit, error) {

	query := `INSERT INTO units(code, name) VALUES($1, $2) RETURNING id, code, name, is_active`

	var u Unit

	err := r.db.QueryRow(
		ctx,
		query,
		req.Kode,
		req.Name,
	).Scan(
		&u.ID,
		&u.Kode,
		&u.Name,
		&u.IsActive,
	)

	if err != nil {
		return nil, err
	}

	return &u, nil

}

func (r *Repository) Update(ctx context.Context, id string, req UpdateUnitRequest) (*Unit, error) {
	query := `UPDATE units SET code = $1,name = $2, updated_at = NOW() WHERE id = $3 RETURNING id, code, name`

	var u Unit

	err := r.db.QueryRow(
		ctx,
		query,
		req.Kode,
		req.Name,
		id,
	).Scan(
		&u.ID,
		&u.Kode,
		&u.Name,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUnitNotFound
		}

		return nil, err
	}

	return &u, nil

}

func (r *Repository) IsUsed(ctx context.Context, id string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM products WHERE unit_id = $1)`

	var used bool

	err := r.db.QueryRow(ctx, query, id).Scan(&used)

	return used, err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	query := `UPDATE units SET is_active = FALSE, updated_at = NOW() WHERE id=$1::uuid`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrUnitNotFound
	}

	return err
}
