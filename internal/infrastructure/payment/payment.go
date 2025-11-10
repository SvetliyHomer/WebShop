package payment

// MockPayment — фейковая оплата
type MockPayment struct{}

// Pay — просто возвращает true
func (MockPayment) Pay() bool {
	return true
}
