package application

import (
	"shop/internal/domain/order"
	"shop/internal/infrastructure/events"
	"shop/internal/infrastructure/payment"
)

// OrderManager — описывает структуру менеджера заказов
type OrderManager struct {
	payment payment.PaymentSystem
	notify  events.NotificationSystem
}

type PaymentSystem interface {
	Pay(amount int) bool
}

type NotificationSystem interface {
	Pay(amount int) bool
}

// Создание нового менеджера заказов
func NewOrderManager(pay payment.PaymentSystem, notify events.NotificationSystem) *OrderManager {
	return &OrderManager{
		payment: pay, 
		notify: notify,
	}
}

// Создание оплаты заказа с проверкой
func (m *OrderManager) PayOrder(o *order.Order) error {
	if !m.payment.Pay(o.GetTotal()) {
		return nil
	}
	if err := o.SetPaid(); err != nil {
		return err
	}
	m.notify.Notify("Заказ оплачен", o.ID())
	return nil
}

// Создание передачи заказа с проверкой факта передачи
func (m *OrderManager) DeliverOrder(o *order.Order) error {
	if err := o.SetDelivered(); err != nil {
		return err
	}
	m.notify.Notify("Заказ передан в доставку", o.ID())
	return nil
}

// Создание подтверждения получения заказа с проверкой
func (m *OrderManager) AcceptOrder(o *order.Order) error {
	if err := o.SetAccepted(); err != nil {
		return err
	}
	m.notify.Notify("Заказ получен клиентом", o.ID())
	return nil
}
