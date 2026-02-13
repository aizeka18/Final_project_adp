package repositories

import (
	"database/sql"
	"errors"

	"pet_store_platform/internal/models"
)

type FavoriteRepo struct{ db *sql.DB }

func NewFavoriteRepo(db *sql.DB) *FavoriteRepo { return &FavoriteRepo{db: db} }

func (r *FavoriteRepo) TogglePet(userID, petID int64) (bool, error) {
	var id int64
	err := r.db.QueryRow(`SELECT id FROM favorites WHERE user_id=$1 AND pet_id=$2`, userID, petID).Scan(&id)
	if err == nil {
		_, err = r.db.Exec(`DELETE FROM favorites WHERE id=$1`, id)
		return false, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	_, err = r.db.Exec(`INSERT INTO favorites (user_id, pet_id, product_id) VALUES ($1,$2,NULL)`, userID, petID)
	return true, err
}

func (r *FavoriteRepo) ToggleProduct(userID, productID int64) (bool, error) {
	var id int64
	err := r.db.QueryRow(`SELECT id FROM favorites WHERE user_id=$1 AND product_id=$2`, userID, productID).Scan(&id)
	if err == nil {
		_, err = r.db.Exec(`DELETE FROM favorites WHERE id=$1`, id)
		return false, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	_, err = r.db.Exec(`INSERT INTO favorites (user_id, pet_id, product_id) VALUES ($1,NULL,$2)`, userID, productID)
	return true, err
}

func (r *FavoriteRepo) List(userID int64, limit, offset int) ([]models.Favorite, error) {
	if limit <= 0 || limit > 200 {
		limit = 200
	}
	rows, err := r.db.Query(`
		SELECT id, user_id, pet_id, product_id, created_at
		FROM favorites
		WHERE user_id=$1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Favorite
	for rows.Next() {
		var f models.Favorite
		if err := rows.Scan(&f.ID, &f.UserID, &f.PetID, &f.ProductID, &f.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *FavoriteRepo) Count(userID int64) (int, error) {
	var c int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM favorites WHERE user_id=$1`, userID).Scan(&c)
	return c, err
}

func (r *FavoriteRepo) UserLikedPetIDs(userID int64) ([]int64, error) {
	rows, err := r.db.Query(`SELECT pet_id FROM favorites WHERE user_id=$1 AND pet_id IS NOT NULL`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *FavoriteRepo) UserLikedProductIDs(userID int64) ([]int64, error) {
	rows, err := r.db.Query(`SELECT product_id FROM favorites WHERE user_id=$1 AND product_id IS NOT NULL`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
