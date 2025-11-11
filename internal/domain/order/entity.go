package order

import (
	"errors"
	"time"
)


type OrderID int
type OrderStatus string

// Задание статусов заказа
const (
	StatusNew       = "NEW"
	StatusPaid      = "PAID"
	StatusDelivered = "DELIVERED"
	StatusAccepted  = "ACCEPTED"
)

type OrderItem struct {
	OrderItemName string
	OrderItemPrice int 
}

// Order — описание структуры для заказа
type Order struct {
	id     		OrderID
	status 		OrderStatus
	items 		[]OrderItem
	events 		[]string
	createdAt 	time.Time
	updatedAt 	time.Time
} 

// Создание нового заказа
func NewOrder(id OrderID, items []OrderItem) *Order {
	now := time.Now()
	return &Order{
		id:     id,
		status: StatusNew,
		items: 	items,
		events: []string{"Order_Created"},
		createdAt: now,
		updatedAt: now,
	}
}

func (o *Order) ID() OrderID {
	return o.id
}

func (o *Order) Status() OrderStatus {
	return o.status
}


func (o *Order) Items() []OrderItem {
	return o.items
}


func (o *Order) Events() []string {
	return o.events
}


func (o *Order) CreatedAt() time.Time {
	return o.createdAt
}


func (o *Order) UpdatedAt() time.Time {
	return o.updatedAt
}

func (o *Order) GetTotal() int {
	total := 0
	for _, item := range o.items {
		total +=item.OrderItemPrice
	}
	return total
}

// Изменение статуса: оплачено
func (o *Order) SetPaid() error {
	if o.status != StatusNew {
		return errors.New("оплатить можно только новый заказ")
	}
	o.status = StatusPaid
	o.events = append(o.events, "Order_Paid")
	o.updatedAt = time.Now()
	return nil
}

// Изменение статуса: доставлено
func (o *Order) SetDelivered() error {
	if o.status != StatusPaid {
		return errors.New("доставить можно только оплаченный заказ")
	}
	o.status = StatusDelivered
	o.events = append(o.events, "Order_Delivered")
	o.updatedAt = time.Now()
	return nil
}

// Изменение статуса: получено клиентом
func (o *Order) SetAccepted() error {
	if o.status != StatusDelivered {
		return errors.New("принять можно только доставленный заказ")
	}
	o.status = StatusAccepted
	o.events = append(o.events, "Order_Accepted")
	o.updatedAt = time.Now()
	return nil
}

