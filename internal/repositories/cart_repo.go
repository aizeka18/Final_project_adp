package repositories

import (
	"database/sql"
	"errors"

	"pet_store_platform/internal/models"
)

type CartRepo struct{ db *sql.DB }

func NewCartRepo(db *sql.DB) *CartRepo { return &CartRepo{db: db} }

// Upsert by (user_id, pet_id) or (user_id, product_id)
func (r *CartRepo) AddPet(userID, petID int64, qty int) (models.CartItem, error) {
	if qty <= 0 {
		qty = 1
	}

	// If exists, increase quantity
	_, err := r.db.Exec(`
  INSERT INTO cart_items (user_id, pet_id, product_id, quantity)
  VALUES ($1,$2,NULL,$3)
  ON CONFLICT (user_id, pet_id) WHERE pet_id IS NOT NULL
  DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity
`, userID, petID, qty)
	if err != nil {
		return models.CartItem{}, err
	}

	return r.GetByUserAndPet(userID, petID)
}

func (r *CartRepo) AddProduct(userID, productID int64, qty int) (models.CartItem, error) {
	if qty <= 0 {
		qty = 1
	}

	_, err := r.db.Exec(`
  INSERT INTO cart_items (user_id, pet_id, product_id, quantity)
  VALUES ($1,NULL,$2,$3)
  ON CONFLICT (user_id, product_id) WHERE product_id IS NOT NULL
  DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity
`, userID, productID, qty)
	if err != nil {
		return models.CartItem{}, err
	}

	return r.GetByUserAndProduct(userID, productID)
}

func (r *CartRepo) GetByID(id int64) (models.CartItem, error) {
	var it models.CartItem
	err := r.db.QueryRow(`
		SELECT id, user_id, pet_id, product_id, quantity, created_at
		FROM cart_items WHERE id=$1
	`, id).Scan(&it.ID, &it.UserID, &it.PetID, &it.ProductID, &it.Quantity, &it.CreatedAt)
	return it, err
}

func (r *CartRepo) GetByUserAndPet(userID, petID int64) (models.CartItem, error) {
	var it models.CartItem
	err := r.db.QueryRow(`
		SELECT id, user_id, pet_id, product_id, quantity, created_at
		FROM cart_items WHERE user_id=$1 AND pet_id=$2
	`, userID, petID).Scan(&it.ID, &it.UserID, &it.PetID, &it.ProductID, &it.Quantity, &it.CreatedAt)
	return it, err
}

func (r *CartRepo) GetByUserAndProduct(userID, productID int64) (models.CartItem, error) {
	var it models.CartItem
	err := r.db.QueryRow(`
		SELECT id, user_id, pet_id, product_id, quantity, created_at
		FROM cart_items WHERE user_id=$1 AND product_id=$2
	`, userID, productID).Scan(&it.ID, &it.UserID, &it.PetID, &it.ProductID, &it.Quantity, &it.CreatedAt)
	return it, err
}

func (r *CartRepo) List(userID int64) ([]models.CartItem, error) {
	rows, err := r.db.Query(`
		SELECT id, user_id, pet_id, product_id, quantity, created_at
		FROM cart_items
		WHERE user_id=$1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.CartItem
	for rows.Next() {
		var it models.CartItem
		if err := rows.Scan(&it.ID, &it.UserID, &it.PetID, &it.ProductID, &it.Quantity, &it.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *CartRepo) UpdateQuantity(id int64, userID int64, qty int) error {
	if qty <= 0 {
		return errors.New("quantity must be > 0")
	}
	res, err := r.db.Exec(`UPDATE cart_items SET quantity=$1 WHERE id=$2 AND user_id=$3`, qty, id, userID)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *CartRepo) Delete(id int64, userID int64) error {
	res, err := r.db.Exec(`DELETE FROM cart_items WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *CartRepo) Clear(userID int64) error {
	_, err := r.db.Exec(`DELETE FROM cart_items WHERE user_id=$1`, userID)
	return err
}

func (r *CartRepo) Count(userID int64) (int, error) {
	var c int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM cart_items WHERE user_id=$1`, userID).Scan(&c)
	return c, err
}
