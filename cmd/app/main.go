package main

import (
	"shop/internal/application"
	"shop/internal/domain/order"
	"shop/internal/infrastructure/events"
	"shop/internal/infrastructure/payment"
)

func main() {
	// Создание нового заказа
	o := order.NewOrder(1)

	// Подключение оплаты
	pay := payment.MockPayment{}

	// Подключение уведомлений
	notify := events.ConsoleEventPublisher{}

	// Создание менеджера заказов
	manager := application.NewOrderManager(pay, notify)

	// Изменение статусов заказа,
	// начиная с оплаты
	// и заканчивая подтверждением
	manager.PayOrder(o)
	manager.DeliverOrder(o)
	manager.AcceptOrder(o)
}
