package money

import "testing"

func TestText(t *testing.T) {
	for _, c := range []struct {
		amount   int
		currency string
		want     string
	}{
		{150000, "INR", "INR 1,500.00"}, {5, "INR", "INR 0.05"}, {0, "USD", "USD 0.00"}, {123456789, "USD", "USD 1,234,567.89"},
		{1500, "JPY", "JPY 1,500"}, {1500, "KWD", "KWD 1.500"}, {-250, "EUR", "EUR -2.50"},
	} {
		if got := Text(c.amount, c.currency); got != c.want {
			t.Errorf("%d %s gave %q, want %q", c.amount, c.currency, got, c.want)
		}
	}
}
