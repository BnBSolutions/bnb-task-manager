package telegram

import "testing"

func TestFormatMinutes(t *testing.T) {
	cases := map[int]string{0: "0m", 45: "45m", 60: "1h", 330: "5h 30m"}
	for in, want := range cases {
		if got := FormatMinutes(in); got != want {
			t.Errorf("FormatMinutes(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatMoney(t *testing.T) {
	cases := map[int64]string{0: "0 EUR", 125050: "1 250.50 EUR", 100000000: "1 000 000 EUR"}
	for in, want := range cases {
		if got := FormatMoney(in, "EUR"); got != want {
			t.Errorf("FormatMoney(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestTextsComplete(t *testing.T) {
	for key := range texts["ro"] {
		for _, lang := range []string{"ru", "en"} {
			if _, ok := texts[lang][key]; !ok {
				t.Errorf("missing %s text %q", lang, key)
			}
		}
	}
}
