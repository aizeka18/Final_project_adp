package repositories

import (
	"database/sql"
	"fmt"
	"strings"

	"pet_store_platform/internal/models"
)

type PetRepo struct{ db *sql.DB }

func NewPetRepo(db *sql.DB) *PetRepo { return &PetRepo{db: db} }

type PetQuery struct {
	Search string
	Breed  string
	Status string
	Min    *int
	Max    *int
	Sort   string // price_asc|price_desc|newest|popular
	Limit  int
	Offset int
}

func (r *PetRepo) Create(p models.Pet) (models.Pet, error) {
	var out models.Pet
	err := r.db.QueryRow(`
		INSERT INTO pets (owner_id,name,breed,age_months,price,status,image_url)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id,owner_id,name,breed,age_months,price,status,image_url,views,created_at,updated_at
	`, p.OwnerID, p.Name, p.Breed, p.AgeMonths, p.Price, p.Status, p.ImageURL).Scan(
		&out.ID, &out.OwnerID, &out.Name, &out.Breed, &out.AgeMonths, &out.Price, &out.Status, &out.ImageURL,
		&out.Views, &out.CreatedAt, &out.UpdatedAt,
	)
	// likes computed later
	return out, err
}

func (r *PetRepo) GetByIDWithLikes(id int64) (models.Pet, error) {
	var p models.Pet
	err := r.db.QueryRow(`
		SELECT
			p.id,p.owner_id,p.name,p.breed,p.age_months,p.price,p.status,p.image_url,p.views,p.created_at,p.updated_at,
			COALESCE(f.cnt,0) AS likes
		FROM pets p
		LEFT JOIN (
			SELECT pet_id, COUNT(*) cnt
			FROM favorites
			WHERE pet_id IS NOT NULL
			GROUP BY pet_id
		) f ON f.pet_id = p.id
		WHERE p.id=$1
	`, id).Scan(
		&p.ID, &p.OwnerID, &p.Name, &p.Breed, &p.AgeMonths, &p.Price, &p.Status, &p.ImageURL, &p.Views, &p.CreatedAt, &p.UpdatedAt,
		&p.Likes,
	)
	return p, err
}

func (r *PetRepo) List(q PetQuery) ([]models.Pet, error) {
	if q.Limit <= 0 || q.Limit > 100 {
		q.Limit = 24
	}

	where := []string{"1=1"}
	args := []any{}
	argn := 1

	if s := strings.TrimSpace(q.Search); s != "" {
		where = append(where, fmt.Sprintf("(LOWER(p.name) LIKE $%d OR LOWER(p.breed) LIKE $%d)", argn, argn))
		args = append(args, "%"+strings.ToLower(s)+"%")
		argn++
	}
	if b := strings.TrimSpace(q.Breed); b != "" {
		where = append(where, fmt.Sprintf("p.breed = $%d", argn))
		args = append(args, b)
		argn++
	}
	if st := strings.TrimSpace(q.Status); st != "" {
		where = append(where, fmt.Sprintf("p.status = $%d", argn))
		args = append(args, st)
		argn++
	}
	if q.Min != nil {
		where = append(where, fmt.Sprintf("p.price >= $%d", argn))
		args = append(args, *q.Min)
		argn++
	}
	if q.Max != nil {
		where = append(where, fmt.Sprintf("p.price <= $%d", argn))
		args = append(args, *q.Max)
		argn++
	}

	orderBy := "p.created_at DESC"
	switch q.Sort {
	case "price_asc":
		orderBy = "p.price ASC, p.created_at DESC"
	case "price_desc":
		orderBy = "p.price DESC, p.created_at DESC"
	case "newest":
		orderBy = "p.created_at DESC"
	case "popular":
		orderBy = "likes DESC, p.created_at DESC"
	}

	args = append(args, q.Limit, q.Offset)
	query := fmt.Sprintf(`
		SELECT
			p.id,p.owner_id,p.name,p.breed,p.age_months,p.price,p.status,p.image_url,p.views,p.created_at,p.updated_at,
			COALESCE(f.cnt,0) AS likes
		FROM pets p
		LEFT JOIN (
			SELECT pet_id, COUNT(*) cnt
			FROM favorites
			WHERE pet_id IS NOT NULL
			GROUP BY pet_id
		) f ON f.pet_id = p.id
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, strings.Join(where, " AND "), orderBy, argn, argn+1)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Pet
	for rows.Next() {
		var p models.Pet
		if err := rows.Scan(
			&p.ID, &p.OwnerID, &p.Name, &p.Breed, &p.AgeMonths, &p.Price, &p.Status, &p.ImageURL, &p.Views, &p.CreatedAt, &p.UpdatedAt,
			&p.Likes,
		); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *PetRepo) Update(id int64, p models.Pet) (models.Pet, error) {
	var out models.Pet
	err := r.db.QueryRow(`
		UPDATE pets
		SET name=$1,breed=$2,age_months=$3,price=$4,status=$5,image_url=$6,updated_at=NOW()
		WHERE id=$7
		RETURNING id,owner_id,name,breed,age_months,price,status,image_url,views,created_at,updated_at
	`, p.Name, p.Breed, p.AgeMonths, p.Price, p.Status, p.ImageURL, id).Scan(
		&out.ID, &out.OwnerID, &out.Name, &out.Breed, &out.AgeMonths, &out.Price, &out.Status, &out.ImageURL,
		&out.Views, &out.CreatedAt, &out.UpdatedAt,
	)
	return out, err
}

func (r *PetRepo) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM pets WHERE id=$1`, id)
	return err
}

func (r *PetRepo) CountByOwner(ownerID int64) (int, error) {
	var c int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM pets WHERE owner_id=$1`, ownerID).Scan(&c)
	return c, err
}

func (r *PetRepo) DistinctBreeds() ([]string, error) {
	rows, err := r.db.Query(`SELECT DISTINCT breed FROM pets ORDER BY breed ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var b string
		if err := rows.Scan(&b); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *PetRepo) IncrementViews(id int64) error {
	_, err := r.db.Exec(`UPDATE pets SET views = views + 1 WHERE id=$1`, id)
	return err
}
