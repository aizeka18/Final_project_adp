package repositories

import (
	"database/sql"
	"errors"
	"time"

	"pet_store_platform/internal/models"
)

type UserRepo struct{ db *sql.DB }

func NewUserRepo(db *sql.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) Create(name, email, passwordHash, role string) (models.User, error) {
	var u models.User
	err := r.db.QueryRow(`
		INSERT INTO users (name,email,password_hash,role)
		VALUES ($1,$2,$3,$4)
		RETURNING id,name,email,role,created_at,updated_at
	`, name, email, passwordHash, role).Scan(
		&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt,
	)
	return u, err
}

func (r *UserRepo) GetByEmail(email string) (models.User, error) {
	var u models.User
	err := r.db.QueryRow(`
		SELECT id,name,email,password_hash,role,created_at,updated_at
		FROM users WHERE email=$1
	`, email).Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt,
	)
	return u, err
}

func (r *UserRepo) GetByID(id int64) (models.User, error) {
	var u models.User
	err := r.db.QueryRow(`
		SELECT id,name,email,password_hash,role,created_at,updated_at
		FROM users WHERE id=$1
	`, id).Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt,
	)
	return u, err
}

func (r *UserRepo) List(limit, offset int) ([]models.User, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := r.db.Query(`
		SELECT id,name,email,role,created_at,updated_at
		FROM users
		ORDER BY id DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *UserRepo) Update(id int64, name, email, role *string) (models.User, error) {
	current, err := r.GetByID(id)
	if err != nil {
		return models.User{}, err
	}
	newName := current.Name
	newEmail := current.Email
	newRole := current.Role

	if name != nil {
		newName = *name
	}
	if email != nil {
		newEmail = *email
	}
	if role != nil {
		newRole = *role
	}

	var u models.User
	err = r.db.QueryRow(`
		UPDATE users
		SET name=$1,email=$2,role=$3,updated_at=$4
		WHERE id=$5
		RETURNING id,name,email,role,created_at,updated_at
	`, newName, newEmail, newRole, time.Now(), id).Scan(
		&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt,
	)
	return u, err
}

func (r *UserRepo) UpdatePassword(id int64, passwordHash string) error {
	res, err := r.db.Exec(`UPDATE users SET password_hash=$1, updated_at=$2 WHERE id=$3`, passwordHash, time.Now(), id)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return errors.New("not found")
	}
	return nil
}

func (r *UserRepo) Delete(id int64) error {
	res, err := r.db.Exec(`DELETE FROM users WHERE id=$1`, id)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return sql.ErrNoRows
	}
	return nil
}
