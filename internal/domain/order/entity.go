package order

import "errors"

// Задание статусов заказа
const (
	StatusNew       = "NEW"
	StatusPaid      = "PAID"
	StatusDelivered = "DELIVERED"
	StatusAccepted  = "ACCEPTED"
)

// Order — описание структуры для заказа
type Order struct {
	ID     int
	Status string
	Total  int
	Events []string
}

// Создание нового заказа
func NewOrder(id int) *Order {
	return &Order{
		ID:     id,
		Status: StatusNew,
	}
}

// Изменение статуса: оплачено
func (o *Order) SetPaid() error {
	if o.Status != StatusNew {
		return errors.New("оплатить можно только новый заказ")
	}
	o.Status = StatusPaid
	o.Events = append(o.Events, "Order_Paid")
	return nil
}

// Изменение статуса: доставлено
func (o *Order) SetDelivered() error {
	if o.Status != StatusPaid {
		return errors.New("доставить можно только оплаченный заказ")
	}
	o.Status = StatusDelivered
	o.Events = append(o.Events, "Order_Delivered")
	return nil
}

// Изменение статуса: получено клиентом
func (o *Order) SetAccepted() error {
	if o.Status != StatusDelivered {
		return errors.New("принять можно только доставленный заказ")
	}
	o.Status = StatusAccepted
	o.Events = append(o.Events, "Order_Accepted")
	return nil
}
