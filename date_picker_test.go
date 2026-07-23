package datepicker

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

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

func TestYearComboEntryValidator(t *testing.T) {
	test.NewApp()

	entry := newYearComboEntry([]string{"2026"}, func() string { return "2026" })

	entry.SetText("2026")
	if err := entry.Validate(); err != nil {
		t.Fatalf("Validate() with a valid 4-digit year = %v, want nil", err)
	}

	entry.SetText("202")
	if err := entry.Validate(); err == nil {
		t.Fatalf("Validate() with an incomplete year = nil, want an error")
	}
}

func TestYearComboEntryFocusLostRevertsInvalidInput(t *testing.T) {
	test.NewApp()

	entry := newYearComboEntry([]string{"2026"}, func() string { return "2026" })

	entry.SetText("202")
	entry.FocusLost()

	if entry.Text != "2026" {
		t.Fatalf("after FocusLost() with incomplete input, Text = %q, want %q (reverted)", entry.Text, "2026")
	}
}

func TestYearComboEntryFocusLostKeepsValidInput(t *testing.T) {
	test.NewApp()

	entry := newYearComboEntry([]string{"2026"}, func() string { return "2026" })

	entry.SetText("1998")
	entry.FocusLost()

	if entry.Text != "1998" {
		t.Fatalf("after FocusLost() with a valid year, Text = %q, want %q (unchanged)", entry.Text, "1998")
	}
}
