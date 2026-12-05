package service

import (
	"errors"
	"testing"

	"refactoring/order"
)

// fakeRepository — тестовая подстановка RepositoryWriter (без БД).
type fakeRepository struct {
	saved []order.Order
	err   error
}

func (f *fakeRepository) SaveOrder(o order.Order) error {
	if f.err != nil {
		return f.err
	}
	f.saved = append(f.saved, o)
	return nil
}

// fakeNotifier — тестовая подстановка Notifier (без реальной отправки).
type fakeNotifier struct {
	customers []string
	err       error
}

func (f *fakeNotifier) Send(customer string) error {
	if f.err != nil {
		return f.err
	}
	f.customers = append(f.customers, customer)
	return nil
}

func TestCreateOrder_SavesAndNotifies(t *testing.T) {
	repo := &fakeRepository{}
	notif := &fakeNotifier{}

	svc := NewOrderService(repo, notif)

	if err := svc.CreateOrder("Иван", []string{"apple"}, 10.5); err != nil {
		t.Fatalf("CreateOrder() error = %v, want nil", err)
	}

	if len(repo.saved) != 1 {
		t.Fatalf("saved orders = %d, want 1", len(repo.saved))
	}
	got := repo.saved[0]
	if got.Customer != "Иван" || got.Total != 10.5 || got.Status != "pending" || got.Products != "[apple]" {
		t.Errorf("saved order = %+v, want customer=Иван, total=10.5, status=pending, products=[apple]", got)
	}

	if len(notif.customers) != 1 || notif.customers[0] != "Иван" {
		t.Errorf("notified customers = %v, want [Иван]", notif.customers)
	}
}

func TestCreateOrder_RepositoryError(t *testing.T) {
	repoErr := errors.New("db is down")
	svc := NewOrderService(&fakeRepository{err: repoErr}, &fakeNotifier{})

	if err := svc.CreateOrder("Иван", nil, 1); err == nil {
		t.Fatal("CreateOrder() error = nil, want error when repository fails")
	}
}

func TestCreateOrder_NotifierError(t *testing.T) {
	notifErr := errors.New("smtp unavailable")
	svc := NewOrderService(&fakeRepository{}, &fakeNotifier{err: notifErr})

	if err := svc.CreateOrder("Иван", nil, 1); err == nil {
		t.Fatal("CreateOrder() error = nil, want error when notifier fails")
	}
}
