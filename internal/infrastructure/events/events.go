package events

import "fmt"

// ConsoleEventPublisher — вывод событий
type ConsoleEventPublisher struct{}

// Создание метода вывода сообщений
func (ConsoleEventPublisher) Notify(message string, orderID int) {
	fmt.Println("Уведомление:", message, "| Заказ ID:", orderID)
}
