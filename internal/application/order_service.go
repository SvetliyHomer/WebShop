package application

import "shop/internal/domain/order"

// OrderManager — описывает структуру менеджера заказов
type OrderManager struct {
	payment order.PaymentSystem
	notify  order.NotificationSystem
}

// Создание нового менеджера заказов
func NewOrderManager(payment order.PaymentSystem, notify order.NotificationSystem) *OrderManager {
	return &OrderManager{payment, notify}
}

// Создание оплаты заказа с проверкой
func (m *OrderManager) PayOrder(o *order.Order) error {
	if !m.payment.Pay() {
		return nil
	}
	if err := o.SetPaid(); err != nil {
		return err
	}
	m.notify.Notify("Заказ оплачен", o.ID)
	return nil
}

// Создание передачи заказа с проверкой факта передачи
func (m *OrderManager) DeliverOrder(o *order.Order) error {
	if err := o.SetDelivered(); err != nil {
		return err
	}
	m.notify.Notify("Заказ передан в доставку", o.ID)
	return nil
}

// Создание подтверждения получения заказа с проверкой
func (m *OrderManager) AcceptOrder(o *order.Order) error {
	if err := o.SetAccepted(); err != nil {
		return err
	}
	m.notify.Notify("Заказ получен клиентом", o.ID)
	return nil
}
