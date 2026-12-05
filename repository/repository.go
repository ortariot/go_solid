package repository

import "refactoring/order"

type RepositoryWriter interface {
	SaveOrder(order.Order) error
}
