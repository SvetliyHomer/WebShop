package order

// Создание интерфейса для оплаты
type PaymentSystem interface {
	Pay() bool
}

// Создание интерфейса для уведомлений
type NotificationSystem interface {
	Notify(message string, orderID int)
}
