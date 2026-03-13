package model

import "testing"

func TestCanTransitionOrder(t *testing.T) {
	if !CanTransitionOrder(OrderStatusPendingPayment, OrderStatusPaid) {
		t.Fatal("pending payment should transition to paid")
	}
	if CanTransitionOrder(OrderStatusPaid, OrderStatusCancelled) {
		t.Fatal("paid should not transition to cancelled")
	}
}

func TestCanTransitionPayment(t *testing.T) {
	if !CanTransitionPayment(PaymentStatusInit, PaymentStatusExpired) {
		t.Fatal("init should transition to expired")
	}
	if CanTransitionPayment(PaymentStatusSuccess, PaymentStatusFailed) {
		t.Fatal("success should not transition to failed")
	}
}

