package repositories

import (
	"database/sql"
	"errors"

	"pet_store_platform/internal/models"
)

type OrderRepo struct{ db *sql.DB }

func NewOrderRepo(db *sql.DB) *OrderRepo { return &OrderRepo{db: db} }

// Create order + items inside tx. Items already price-calculated.
func (r *OrderRepo) CreateWithItems(userID int64, status string, total int, items []models.OrderItem) (models.Order, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return models.Order{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var orderID int64
	err = tx.QueryRow(`
		INSERT INTO orders (user_id, status, total_amount)
		VALUES ($1,$2,$3)
		RETURNING id
	`, userID, status, total).Scan(&orderID)
	if err != nil {
		return models.Order{}, err
	}

	for _, it := range items {
		_, err := tx.Exec(`
			INSERT INTO order_items (order_id, pet_id, product_id, quantity, unit_price)
			VALUES ($1,$2,$3,$4,$5)
		`, orderID, it.PetID, it.ProductID, it.Quantity, it.UnitPrice)
		if err != nil {
			return models.Order{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return models.Order{}, err
	}

	return r.GetByIDExpanded(orderID, userID)
}

func (r *OrderRepo) List(userID int64, limit, offset int) ([]models.Order, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := r.db.Query(`
		SELECT id, user_id, status, total_amount, created_at
		FROM orders
		WHERE user_id=$1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Order
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.TotalAmount, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (r *OrderRepo) GetByID(id int64, userID int64) (models.Order, error) {
	var o models.Order
	err := r.db.QueryRow(`
		SELECT id, user_id, status, total_amount, created_at
		FROM orders
		WHERE id=$1 AND user_id=$2
	`, id, userID).Scan(&o.ID, &o.UserID, &o.Status, &o.TotalAmount, &o.CreatedAt)
	return o, err
}

func (r *OrderRepo) GetItems(id int64) ([]models.OrderItem, error) {
	rows, err := r.db.Query(`
		SELECT id, order_id, pet_id, product_id, quantity, unit_price
		FROM order_items
		WHERE order_id=$1
		ORDER BY id ASC
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.OrderItem
	for rows.Next() {
		var it models.OrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.PetID, &it.ProductID, &it.Quantity, &it.UnitPrice); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *OrderRepo) GetByIDExpanded(id int64, userID int64) (models.Order, error) {
	o, err := r.GetByID(id, userID)
	if err != nil {
		return models.Order{}, err
	}
	items, err := r.GetItems(id)
	if err != nil {
		return models.Order{}, err
	}
	o.Items = items
	return o, nil
}

func (r *OrderRepo) UpdateStatus(id int64, userID int64, status string) error {
	// user can cancel if Created
	if status != "Canceled" {
		return errors.New("only cancel supported for user")
	}

	res, err := r.db.Exec(`
		UPDATE orders
		SET status=$1
		WHERE id=$2 AND user_id=$3 AND status='Created'
	`, status, id, userID)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *OrderRepo) CountByUser(userID int64) (int, error) {
	var c int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM orders WHERE user_id=$1`, userID).Scan(&c)
	return c, err
}
