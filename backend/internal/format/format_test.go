package format

import "testing"

func TestMinutes(t *testing.T) {
	cases := map[int]string{0: "0m", 45: "45m", 60: "1h", 330: "5h 30m"}
	for in, want := range cases {
		if got := Minutes(in); got != want {
			t.Errorf("Minutes(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestMoney(t *testing.T) {
	cases := map[int64]string{0: "0 EUR", 125050: "1 250.50 EUR", 100000000: "1 000 000 EUR"}
	for in, want := range cases {
		if got := Money(in, "EUR"); got != want {
			t.Errorf("Money(%d) = %q, want %q", in, got, want)
		}
	}
}
