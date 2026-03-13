package model

func CanTransitionOrder(from, to string) bool {
	return from == OrderStatusPendingPayment && (to == OrderStatusPaid || to == OrderStatusCancelled)
}

func CanTransitionPayment(from, to string) bool {
	return from == PaymentStatusInit && (to == PaymentStatusSuccess || to == PaymentStatusFailed || to == PaymentStatusExpired)
}
