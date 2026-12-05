package repository

import "refactoring/order"

type InMemoryRepository struct {
	orders []order.Order
}

var _ RepositoryWriter = (*InMemoryRepository)(nil)

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{}
}

func (r *InMemoryRepository) SaveOrder(o order.Order) error {
	o.ID = len(r.orders) + 1
	r.orders = append(r.orders, o)
	return nil
}
