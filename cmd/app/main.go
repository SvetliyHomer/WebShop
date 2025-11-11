package main

import (
	"shop/internal/application"
	"shop/internal/domain/order"
	"shop/internal/infrastructure/events"
	"shop/internal/infrastructure/payment"
)

func main() {
	
	items := []order.OrderItem {
		{OrderItemName: "Notebook", OrderItemPrice: 70000},
		{OrderItemName: "Phone", OrderItemPrice: 30000},
		{OrderItemName: "Monitor", OrderItemPrice: 12600},
	}
	// Создание нового заказа
	o := order.NewOrder(1, items)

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
