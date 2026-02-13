package models

import "time"

type User struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"` // user/admin
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type Pet struct {
	ID        int64     `json:"id"`
	OwnerID   int64     `json:"ownerId"`
	Name      string    `json:"name"`
	Breed     string    `json:"breed"`
	AgeMonths int       `json:"ageMonths"`
	Price     int       `json:"price"`
	Status    string    `json:"status"`   // Available/Adopted
	ImageURL  string    `json:"imageUrl"` // remote url ok
	Views     int       `json:"views"`
	Likes     int       `json:"likes"` // computed in list/get
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Product struct {
	ID        int64     `json:"id"`
	OwnerID   int64     `json:"ownerId"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	Price     int       `json:"price"`
	Stock     int       `json:"stock"`
	ImageURL  string    `json:"imageUrl"`
	Views     int       `json:"views"`
	Likes     int       `json:"likes"` // computed
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Favorite struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"userId"`
	PetID     *int64    `json:"petId,omitempty"`
	ProductID *int64    `json:"productId,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type CartItem struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"userId"`
	PetID     *int64    `json:"petId,omitempty"`
	ProductID *int64    `json:"productId,omitempty"`
	Quantity  int       `json:"quantity"`
	CreatedAt time.Time `json:"createdAt"`

	Pet     *Pet     `json:"pet,omitempty"`
	Product *Product `json:"product,omitempty"`
}

type Order struct {
	ID          int64       `json:"id"`
	UserID      int64       `json:"userId"`
	Status      string      `json:"status"` // Created/Paid/Shipped/Completed/Canceled
	TotalAmount int         `json:"totalAmount"`
	CreatedAt   time.Time   `json:"createdAt"`
	Items       []OrderItem `json:"items,omitempty"`
}

type OrderItem struct {
	ID        int64  `json:"id"`
	OrderID   int64  `json:"orderId"`
	PetID     *int64 `json:"petId,omitempty"`
	ProductID *int64 `json:"productId,omitempty"`
	Quantity  int    `json:"quantity"`
	UnitPrice int    `json:"unitPrice"`

	Pet     *Pet     `json:"pet,omitempty"`
	Product *Product `json:"product,omitempty"`
}
