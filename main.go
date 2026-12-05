package main

import (
	"log"

	"refactoring/notifier"
	"refactoring/repository"
	"refactoring/service"
)

func main() {
	repo, err := repository.NewSQLiteRepo("orders.db")
	if err != nil {
		log.Fatal(err)
	}
	defer repo.Close()

	// OrderService с e-mail уведомлениями.
	emailService := service.NewOrderService(repo, notifier.NewEmailSender())
	if err := emailService.CreateOrder("Иван", []string{"apple", "banana"}, 10.5); err != nil {
		log.Fatal(err)
	}

	// OrderService с SMS уведомлениями:
	smsService := service.NewOrderService(repo, notifier.NewSMSSender())
	if err := smsService.CreateOrder("Мария", []string{"milk", "bread"}, 5.2); err != nil {
		log.Fatal(err)
	}

	// OrderService с хранением заказов в памяти:
	memoryService := service.NewOrderService(repository.NewInMemoryRepository(), notifier.NewEmailSender())
	if err := memoryService.CreateOrder("Пётр", []string{"coffee"}, 3.0); err != nil {
		log.Fatal(err)
	}
}
