package services

import (
	"errors"

	"pet_store_platform/internal/models"
	"pet_store_platform/internal/repositories"
)

type OrderService struct {
	orders *repositories.OrderRepo
	cart   *repositories.CartRepo
	pets   *repositories.PetRepo
	prod   *repositories.ProductRepo
}

func NewOrderService(orders *repositories.OrderRepo, cart *repositories.CartRepo, pets *repositories.PetRepo, prod *repositories.ProductRepo) *OrderService {
	return &OrderService{orders: orders, cart: cart, pets: pets, prod: prod}
}

func (s *OrderService) CreateFromCart(userID int64) (models.Order, error) {
	items, err := s.cart.List(userID)
	if err != nil {
		return models.Order{}, err
	}
	if len(items) == 0 {
		return models.Order{}, errors.New("cart is empty")
	}

	var orderItems []models.OrderItem
	total := 0

	for _, it := range items {
		if it.Quantity <= 0 {
			continue
		}
		var unit int

		if it.PetID != nil {
			p, err := s.pets.GetByIDWithLikes(*it.PetID)
			if err != nil {
				return models.Order{}, errors.New("pet not found in cart")
			}
			unit = p.Price
			orderItems = append(orderItems, models.OrderItem{
				PetID:     it.PetID,
				ProductID: nil,
				Quantity:  it.Quantity,
				UnitPrice: unit,
			})
		} else if it.ProductID != nil {
			pr, err := s.prod.GetByIDWithLikes(*it.ProductID)
			if err != nil {
				return models.Order{}, errors.New("product not found in cart")
			}
			unit = pr.Price
			orderItems = append(orderItems, models.OrderItem{
				PetID:     nil,
				ProductID: it.ProductID,
				Quantity:  it.Quantity,
				UnitPrice: unit,
			})
		}

		total += unit * it.Quantity
	}

	o, err := s.orders.CreateWithItems(userID, "Created", total, orderItems)
	if err != nil {
		return models.Order{}, err
	}

	// clear cart after successful create
	_ = s.cart.Clear(userID)

	// expand items with pet/product objects for response
	for i := range o.Items {
		if o.Items[i].PetID != nil {
			p, err := s.pets.GetByIDWithLikes(*o.Items[i].PetID)
			if err == nil {
				o.Items[i].Pet = &p
			}
		}
		if o.Items[i].ProductID != nil {
			pr, err := s.prod.GetByIDWithLikes(*o.Items[i].ProductID)
			if err == nil {
				o.Items[i].Product = &pr
			}
		}
	}

	return o, nil
}

func (s *OrderService) List(userID int64, limit, offset int) ([]models.Order, error) {
	return s.orders.List(userID, limit, offset)
}

func (s *OrderService) GetExpanded(userID int64, id int64) (models.Order, error) {
	o, err := s.orders.GetByIDExpanded(id, userID)
	if err != nil {
		return models.Order{}, err
	}
	for i := range o.Items {
		if o.Items[i].PetID != nil {
			p, err := s.pets.GetByIDWithLikes(*o.Items[i].PetID)
			if err == nil {
				o.Items[i].Pet = &p
			}
		}
		if o.Items[i].ProductID != nil {
			pr, err := s.prod.GetByIDWithLikes(*o.Items[i].ProductID)
			if err == nil {
				o.Items[i].Product = &pr
			}
		}
	}
	return o, nil
}

func (s *OrderService) Cancel(userID int64, id int64) error {
	return s.orders.UpdateStatus(id, userID, "Canceled")
}

func (s *OrderService) Count(userID int64) (int, error) {
	return s.orders.CountByUser(userID)
}
