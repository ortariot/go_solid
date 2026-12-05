package repository

import (
	"path/filepath"
	"testing"

	"refactoring/order"
)

func TestSQLiteRepo_SaveOrder(t *testing.T) {
	// Каждому тесту — своя временная база данных.
	dsn := filepath.Join(t.TempDir(), "orders.db")

	repo, err := NewSQLiteRepo(dsn)
	if err != nil {
		t.Fatalf("NewSQLiteRepo() error = %v, want nil", err)
	}
	defer repo.Close()

	o := order.Order{
		Customer: "Иван",
		Products: "[apple banana]",
		Total:    10.5,
		Status:   "pending",
	}
	if err := repo.SaveOrder(o); err != nil {
		t.Fatalf("SaveOrder() error = %v, want nil", err)
	}

	// Повторное создание репозитория на том же файле не должно ломаться:
	// таблица создаётся через CREATE TABLE IF NOT EXISTS.
	repo2, err := NewSQLiteRepo(dsn)
	if err != nil {
		t.Fatalf("NewSQLiteRepo() second time error = %v, want nil", err)
	}
	defer repo2.Close()

	if err := repo2.SaveOrder(o); err != nil {
		t.Fatalf("SaveOrder() second time error = %v, want nil", err)
	}
}
