package datepicker

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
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

// TestNewDateTimePickerHourAndMinutePropagateOnAccept guards against the bug
// where NewDateTimePicker tracked its own shadowed `when` variable, separate
// from the one NewDatePicker actually submitted via OnActioned: editing the
// hour/minute fields changed a copy nobody read, so Accept always reported
// the initial (usually 00:00) time no matter what was picked.
func TestNewDateTimePickerHourAndMinutePropagateOnAccept(t *testing.T) {
	test.NewApp()

	initial := time.Date(2026, time.July, 23, 0, 0, 0, 0, time.UTC)

	var captured time.Time
	var accepted bool
	dtp := NewDateTimePicker(initial, time.Monday, func(t time.Time, ok bool) {
		captured = t
		accepted = ok
	})

	hourInput, minuteInput := findTimeInputs(t, dtp)

	hourInput.SetText("14")
	minuteInput.SetText("35")

	dtp.OnActioned(true)

	if !accepted {
		t.Fatalf("OnActioned(true) reported accepted = false")
	}
	if captured.Hour() != 14 || captured.Minute() != 35 {
		t.Fatalf("captured time = %s, want hour=14 minute=35", captured.Format("15:04"))
	}
	if captured.Year() != 2026 || captured.Month() != time.July || captured.Day() != 23 {
		t.Fatalf("captured date changed unexpectedly: %s", captured.Format("2006-01-02"))
	}
}

func findTimeInputs(t *testing.T, dtp *DateTimePicker) (hourInput, minuteInput *selectEntry) {
	t.Helper()

	bottom, ok := dtp.container.Objects[2].(*fyne.Container)
	if !ok {
		t.Fatalf("dtp.container.Objects[2] is not a *fyne.Container")
	}

	form, ok := bottom.Objects[1].(*widget.Form)
	if !ok {
		t.Fatalf("bottom.Objects[1] is not a *widget.Form")
	}

	timeRow, ok := form.Items[0].Widget.(*fyne.Container)
	if !ok {
		t.Fatalf("form.Items[0].Widget is not a *fyne.Container")
	}

	hourInput, ok = timeRow.Objects[0].(*selectEntry)
	if !ok {
		t.Fatalf("timeRow.Objects[0] is not a *selectEntry")
	}

	minuteInput, ok = timeRow.Objects[2].(*selectEntry)
	if !ok {
		t.Fatalf("timeRow.Objects[2] is not a *selectEntry")
	}

	return hourInput, minuteInput
}
