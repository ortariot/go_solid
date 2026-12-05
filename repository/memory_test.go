package repository

import (
	"testing"

	"refactoring/order"
)

func TestInMemoryRepository_SaveOrder(t *testing.T) {
	repo := NewInMemoryRepository()

	if err := repo.SaveOrder(order.Order{Customer: "Иван"}); err != nil {
		t.Fatalf("SaveOrder() error = %v, want nil", err)
	}
	if err := repo.SaveOrder(order.Order{Customer: "Мария"}); err != nil {
		t.Fatalf("SaveOrder() error = %v, want nil", err)
	}

	if len(repo.orders) != 2 {
		t.Fatalf("len(orders) = %d, want 2", len(repo.orders))
	}
	if repo.orders[0].ID != 1 || repo.orders[1].ID != 2 {
		t.Errorf("IDs = [%d, %d], want [1, 2]", repo.orders[0].ID, repo.orders[1].ID)
	}
	if repo.orders[0].Customer != "Иван" || repo.orders[1].Customer != "Мария" {
		t.Errorf("customers = [%s, %s], want [Иван, Мария]",
			repo.orders[0].Customer, repo.orders[1].Customer)
	}
}
