package datepicker

import "testing"

func TestParseYearInput(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		wantYear int
		wantOK   bool
	}{
		{"four valid digits", "2026", 2026, true},
		{"three digits is incomplete", "202", 0, false},
		{"one digit is incomplete", "1", 0, false},
		{"empty string", "", 0, false},
		{"non-numeric text", "abcd", 0, false},
		{"five digits is rejected", "20261", 0, false},
		{"leading zero year", "0099", 99, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			year, ok := parseYearInput(tc.input)
			if ok != tc.wantOK {
				t.Fatalf("parseYearInput(%q) ok = %v, want %v", tc.input, ok, tc.wantOK)
			}
			if ok && year != tc.wantYear {
				t.Fatalf("parseYearInput(%q) year = %d, want %d", tc.input, year, tc.wantYear)
			}
		})
	}
}
