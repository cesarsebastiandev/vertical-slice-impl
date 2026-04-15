package products

import "time"

type Product struct {
	ID        int64
	Name      string
	Price     float64
	CreatedAt time.Time
}