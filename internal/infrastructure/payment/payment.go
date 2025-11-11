package payment


// Интерфейс оплаты
type PaymentSystem interface {
	Pay(amount int) bool
}

// MockPayment — фейковая оплата
type MockPayment struct{}

// Pay — оплата
func (MockPayment) Pay(amount int) bool {
	return amount > 0
}
