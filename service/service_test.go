package service

import (
	"errors"
	"testing"

	"refactoring/order"
)

// MockWriter — мок интерфейса RepositoryWriter: не обращается к базе данных,
// просто запоминает переданные заказы и «отрабатывает» без записи.
// Поле err позволяет при необходимости имитировать ошибку сохранения.
type MockWriter struct {
	saved []order.Order
	err   error
}

// SaveOrder «сохраняет» заказ в памяти мока, без реальной базы данных.
func (m *MockWriter) SaveOrder(o order.Order) error {
	if m.err != nil {
		return m.err
	}
	m.saved = append(m.saved, o)
	return nil
}

// MockNotifier — мок интерфейса Notifier: ничего реально не отправляет,
// просто запоминает получателей уведомлений.
type MockNotifier struct {
	customers []string
}

// Send «отправляет» уведомление, без реальной рассылки.
func (m *MockNotifier) Send(customer string) error {
	m.customers = append(m.customers, customer)
	return nil
}

// TestCreateOrder_WithMocks: OrderService работает с моками — заказ
// «сохраняется» и уведомление «отправляется» без обращения к реальной базе
// данных, поэтому тест не зависит от её ошибок.
func TestCreateOrder_WithMocks(t *testing.T) {
	mockRepo := &MockWriter{}
	mockNotifier := &MockNotifier{}

	svc := NewOrderService(mockRepo, mockNotifier)

	if err := svc.CreateOrder("Иван", []string{"apple", "banana"}, 10.5); err != nil {
		t.Fatalf("CreateOrder() error = %v, want nil", err)
	}

	if len(mockRepo.saved) != 1 {
		t.Fatalf("SaveOrder вызван %d раз, want 1", len(mockRepo.saved))
	}
	saved := mockRepo.saved[0]
	if saved.Customer != "Иван" || saved.Total != 10.5 || saved.Status != "pending" {
		t.Errorf("сохранённый заказ = %+v, want customer=Иван, total=10.5, status=pending", saved)
	}

	if len(mockNotifier.customers) != 1 || mockNotifier.customers[0] != "Иван" {
		t.Errorf("уведомления отправлены: %v, want [Иван]", mockNotifier.customers)
	}
}

// TestCreateOrder_SaveError: если мок хранилища имитирует ошибку сохранения,
// CreateOrder возвращает ошибку, и уведомление клиенту не отправляется.
func TestCreateOrder_SaveError(t *testing.T) {
	mockRepo := &MockWriter{err: errors.New("mock: база недоступна")}
	mockNotifier := &MockNotifier{}

	svc := NewOrderService(mockRepo, mockNotifier)

	if err := svc.CreateOrder("Иван", []string{"apple"}, 10.5); err == nil {
		t.Fatal("CreateOrder() error = nil, want error")
	}

	if len(mockRepo.saved) != 0 {
		t.Errorf("заказ не должен быть сохранён, сохранено: %d", len(mockRepo.saved))
	}
	if len(mockNotifier.customers) != 0 {
		t.Errorf("уведомление не должно отправляться при ошибке сохранения, отправлены: %v",
			mockNotifier.customers)
	}
}
