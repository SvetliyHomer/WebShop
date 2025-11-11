package events

import (
	"fmt"
	"shop/internal/domain/order"
)

// Создание интерфейса уведомлений, так как ранее файл сервис удалил
type NotificationSystem interface {
	Notify(message string, orderID order.OrderID)
}

// ConsoleEventPublisher — вывод событий
type ConsoleEventPublisher struct{}

// Создание метода вывода сообщений
func (ConsoleEventPublisher) Notify(message string, orderID order.OrderID) {
	fmt.Printf("Уведомление: %s | Заказ ID: %d\n", message, orderID)
}
