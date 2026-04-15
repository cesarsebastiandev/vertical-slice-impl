package products

import (
	"context"
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db}
}

func (r *Repository) Create(ctx context.Context, p *Product) error {

	query := `
	INSERT INTO products(name,price)
	VALUES($1,$2)
	RETURNING id,created_at`

	return r.db.QueryRowContext(
		ctx,
		query,
		p.Name,
		p.Price,
	).Scan(&p.ID, &p.CreatedAt)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Product, error) {

	var p Product

	err := r.db.QueryRowContext(
		ctx,
		`SELECT id,name,price,created_at FROM products WHERE id=$1`,
		id,
	).Scan(&p.ID, &p.Name, &p.Price, &p.CreatedAt)

	return &p, err
}

func (r *Repository) List(ctx context.Context) ([]Product, error) {

	rows, err := r.db.QueryContext(ctx,
		`SELECT id,name,price,created_at FROM products`,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var products []Product

	for rows.Next() {

		var p Product

		rows.Scan(&p.ID, &p.Name, &p.Price, &p.CreatedAt)

		products = append(products, p)
	}

	return products, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {

	_, err := r.db.ExecContext(ctx,
		`DELETE FROM products WHERE id=$1`,
		id,
	)

	return err
}

func (r *Repository) Update(ctx context.Context, p *Product) error {

	_, err := r.db.ExecContext(
		ctx,
		`UPDATE products SET name=$1, price=$2 WHERE id=$3`,
		p.Name,
		p.Price,
		p.ID,
	)

	return err
}