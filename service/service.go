package service

import (
	"fmt"

	"refactoring/notifier"
	"refactoring/order"
	"refactoring/repository"
)

type OrderService struct {
	repository repository.RepositoryWriter
	notifier   notifier.Notifier
}

func NewOrderService(repo repository.RepositoryWriter, notif notifier.Notifier) *OrderService {
	return &OrderService{
		repository: repo,
		notifier:   notif,
	}
}

func (s *OrderService) CreateOrder(customer string, products []string, total float64) error {
	o := order.Order{
		Customer: customer,
		Products: fmt.Sprintf("%v", products),
		Total:    total,
		Status:   "pending",
	}

	if err := s.repository.SaveOrder(o); err != nil {
		return fmt.Errorf("failed to save order: %w", err)
	}

	if err := s.notifier.Send(customer); err != nil {
		return fmt.Errorf("failed to send notification: %w", err)
	}

	return nil
}
