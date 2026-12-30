package discount

import (
	"errors"
	"testing"
)

func TestPrice(t *testing.T) {
	tests := []struct {
		name   string
		amount int
		tier   Tier
		coupon string
		want   int
	}{
		{"regular, no coupon", 500_00, Regular, "", 500_00},
		{"gold gets 10% off", 500_00, Gold, "", 450_00},
		{"coupon after tier discount", 500_00, Gold, "SAVE100", 350_00},
		{"never below zero", 50_00, Regular, "SAVE100", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Price(tt.amount, tt.tier, tt.coupon)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Price(%d, %v, %q) = %d, want %d", tt.amount, tt.tier, tt.coupon, got, tt.want)
			}
		})
	}
}

func TestPriceErrors(t *testing.T) {
	if _, err := Price(-1, Regular, ""); !errors.Is(err, ErrNegative) {
		t.Errorf("negative amount: got %v, want ErrNegative", err)
	}
	if _, err := Price(100, Regular, "FREE"); err == nil {
		t.Error("unknown coupon: want an error, got nil")
	}
}
