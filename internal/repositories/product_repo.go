package repositories

import (
	"database/sql"
	"fmt"
	"strings"

	"pet_store_platform/internal/models"
)

type ProductRepo struct{ db *sql.DB }

func NewProductRepo(db *sql.DB) *ProductRepo { return &ProductRepo{db: db} }

type ProductQuery struct {
	Search   string
	Category string
	Min      *int
	Max      *int
	Sort     string // price_asc|price_desc|newest|popular
	Limit    int
	Offset   int
}

func (r *ProductRepo) Create(p models.Product) (models.Product, error) {
	var out models.Product
	err := r.db.QueryRow(`
		INSERT INTO products (owner_id,name,category,price,stock,image_url)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id,owner_id,name,category,price,stock,image_url,views,created_at,updated_at
	`, p.OwnerID, p.Name, p.Category, p.Price, p.Stock, p.ImageURL).Scan(
		&out.ID, &out.OwnerID, &out.Name, &out.Category, &out.Price, &out.Stock, &out.ImageURL,
		&out.Views, &out.CreatedAt, &out.UpdatedAt,
	)
	return out, err
}

func (r *ProductRepo) GetByIDWithLikes(id int64) (models.Product, error) {
	var p models.Product
	err := r.db.QueryRow(`
		SELECT
			pr.id,pr.owner_id,pr.name,pr.category,pr.price,pr.stock,pr.image_url,pr.views,pr.created_at,pr.updated_at,
			COALESCE(f.cnt,0) AS likes
		FROM products pr
		LEFT JOIN (
			SELECT product_id, COUNT(*) cnt
			FROM favorites
			WHERE product_id IS NOT NULL
			GROUP BY product_id
		) f ON f.product_id = pr.id
		WHERE pr.id=$1
	`, id).Scan(
		&p.ID, &p.OwnerID, &p.Name, &p.Category, &p.Price, &p.Stock, &p.ImageURL, &p.Views, &p.CreatedAt, &p.UpdatedAt,
		&p.Likes,
	)
	return p, err
}

func (r *ProductRepo) List(q ProductQuery) ([]models.Product, error) {
	if q.Limit <= 0 || q.Limit > 100 {
		q.Limit = 24
	}

	where := []string{"1=1"}
	args := []any{}
	argn := 1

	if s := strings.TrimSpace(q.Search); s != "" {
		where = append(where, fmt.Sprintf("(LOWER(pr.name) LIKE $%d OR LOWER(pr.category) LIKE $%d)", argn, argn))
		args = append(args, "%"+strings.ToLower(s)+"%")
		argn++
	}
	if c := strings.TrimSpace(q.Category); c != "" {
		where = append(where, fmt.Sprintf("pr.category = $%d", argn))
		args = append(args, c)
		argn++
	}
	if q.Min != nil {
		where = append(where, fmt.Sprintf("pr.price >= $%d", argn))
		args = append(args, *q.Min)
		argn++
	}
	if q.Max != nil {
		where = append(where, fmt.Sprintf("pr.price <= $%d", argn))
		args = append(args, *q.Max)
		argn++
	}

	orderBy := "pr.created_at DESC"
	switch q.Sort {
	case "price_asc":
		orderBy = "pr.price ASC, pr.created_at DESC"
	case "price_desc":
		orderBy = "pr.price DESC, pr.created_at DESC"
	case "newest":
		orderBy = "pr.created_at DESC"
	case "popular":
		orderBy = "likes DESC, pr.created_at DESC"
	}

	args = append(args, q.Limit, q.Offset)
	query := fmt.Sprintf(`
		SELECT
			pr.id,pr.owner_id,pr.name,pr.category,pr.price,pr.stock,pr.image_url,pr.views,pr.created_at,pr.updated_at,
			COALESCE(f.cnt,0) AS likes
		FROM products pr
		LEFT JOIN (
			SELECT product_id, COUNT(*) cnt
			FROM favorites
			WHERE product_id IS NOT NULL
			GROUP BY product_id
		) f ON f.product_id = pr.id
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, strings.Join(where, " AND "), orderBy, argn, argn+1)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(
			&p.ID, &p.OwnerID, &p.Name, &p.Category, &p.Price, &p.Stock, &p.ImageURL, &p.Views, &p.CreatedAt, &p.UpdatedAt,
			&p.Likes,
		); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *ProductRepo) Update(id int64, p models.Product) (models.Product, error) {
	var out models.Product
	err := r.db.QueryRow(`
		UPDATE products
		SET name=$1,category=$2,price=$3,stock=$4,image_url=$5,updated_at=NOW()
		WHERE id=$6
		RETURNING id,owner_id,name,category,price,stock,image_url,views,created_at,updated_at
	`, p.Name, p.Category, p.Price, p.Stock, p.ImageURL, id).Scan(
		&out.ID, &out.OwnerID, &out.Name, &out.Category, &out.Price, &out.Stock, &out.ImageURL,
		&out.Views, &out.CreatedAt, &out.UpdatedAt,
	)
	return out, err
}

func (r *ProductRepo) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM products WHERE id=$1`, id)
	return err
}

func (r *ProductRepo) DistinctCategories() ([]string, error) {
	rows, err := r.db.Query(`SELECT DISTINCT category FROM products ORDER BY category ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *ProductRepo) IncrementViews(id int64) error {
	_, err := r.db.Exec(`UPDATE products SET views = views + 1 WHERE id=$1`, id)
	return err
}
