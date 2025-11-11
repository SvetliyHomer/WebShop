package events

import (
	"fmt"
	"shop/internal/domain/order"
)

type NotificationSystem interface {
	Notify(message string, o *order.Order)
}

type ConsoleEventPublisher struct{}

func (ConsoleEventPublisher) Notify(message string, o *order.Order) {
	fmt.Printf("Уведомление: %s | Заказ ID: %d | Сумма: %d\n", message, o.ID(), o.GetTotal())
}
