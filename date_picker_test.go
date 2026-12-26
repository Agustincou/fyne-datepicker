package datepicker

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/lang"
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

func TestBoundedComboEntryValidator(t *testing.T) {
	test.NewApp()

	entry := newBoundedComboEntry([]string{"2026"}, func(s string) bool {
		_, ok := parseYearInput(s)

		return ok
	})

	entry.SetText("2026")
	if err := entry.Validate(); err != nil {
		t.Fatalf("Validate() with a valid 4-digit year = %v, want nil", err)
	}

	entry.SetText("202")
	if err := entry.Validate(); err == nil {
		t.Fatalf("Validate() with an incomplete year = nil, want an error")
	}
}

// TestDateTimePickerValidateReflectsFieldState checks the fyne.Validatable
// contract the surrounding form dialog relies on to keep its confirm button
// disabled: an invalid year/hour/minute must surface as an error from the
// picker itself, and clear once corrected.
func TestDateTimePickerValidateReflectsFieldState(t *testing.T) {
	test.NewApp()

	initial := time.Date(2026, time.July, 23, 10, 20, 0, 0, time.UTC)
	dtp := NewDateTimePicker(initial, time.Monday, func(time.Time, bool) {})

	if err := dtp.Validate(); err != nil {
		t.Fatalf("Validate() on a freshly built picker = %v, want nil", err)
	}

	hourInput, minuteInput := findTimeInputs(t, dtp)

	hourInput.SetText("66")
	if err := dtp.Validate(); err == nil {
		t.Fatalf("Validate() with an out-of-range hour = nil, want an error")
	}

	hourInput.SetText("14")
	if err := dtp.Validate(); err != nil {
		t.Fatalf("Validate() after correcting the hour = %v, want nil", err)
	}

	minuteInput.SetText("78")
	if err := dtp.Validate(); err == nil {
		t.Fatalf("Validate() with an out-of-range minute = nil, want an error")
	}

	minuteInput.SetText("35")
	if err := dtp.Validate(); err != nil {
		t.Fatalf("Validate() after correcting the minute = %v, want nil", err)
	}
}

// TestDateTimePickerNotifiesValidationChanges verifies the picker forwards
// per-keystroke validation changes to the parent that registered via
// SetOnValidationChanged — this is what actually toggles the dialog's
// confirm button as the user types.
func TestDateTimePickerNotifiesValidationChanges(t *testing.T) {
	test.NewApp()

	initial := time.Date(2026, time.July, 23, 10, 20, 0, 0, time.UTC)
	dtp := NewDateTimePicker(initial, time.Monday, func(time.Time, bool) {})

	var lastErr error
	var notified bool
	dtp.SetOnValidationChanged(func(err error) {
		lastErr = err
		notified = true
	})

	if !notified {
		t.Fatalf("SetOnValidationChanged did not report the initial state")
	}
	if lastErr != nil {
		t.Fatalf("initial reported validation = %v, want nil", lastErr)
	}

	hourInput, _ := findTimeInputs(t, dtp)

	hourInput.SetText("66")
	if lastErr == nil {
		t.Fatalf("after typing an invalid hour, reported validation = nil, want an error")
	}

	hourInput.SetText("14")
	if lastErr != nil {
		t.Fatalf("after correcting the hour, reported validation = %v, want nil", lastErr)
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

func findTimeInputs(t *testing.T, dtp *DateTimePicker) (hourInput, minuteInput *boundedComboEntry) {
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

	hourInput, ok = timeRow.Objects[0].(*boundedComboEntry)
	if !ok {
		t.Fatalf("timeRow.Objects[0] is not a *boundedComboEntry")
	}

	minuteInput, ok = timeRow.Objects[2].(*boundedComboEntry)
	if !ok {
		t.Fatalf("timeRow.Objects[2] is not a *boundedComboEntry")
	}

	return hourInput, minuteInput
}

func TestParseHourInput(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		wantHour int
		wantOK   bool
	}{
		{"valid hour", "14", 14, true},
		{"midnight", "00", 0, true},
		{"last valid hour", "23", 23, true},
		{"single digit is valid", "1", 1, true},
		{"single zero is valid", "0", 0, true},
		{"single digit nine", "9", 9, true},
		{"out of range", "66", 0, false},
		{"just past the range", "24", 0, false},
		{"empty string", "", 0, false},
		{"three digits is rejected", "123", 0, false},
		{"non-numeric text", "ab", 0, false},
		{"signed value is rejected", "+1", 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hour, ok := parseHourInput(tc.input)
			if ok != tc.wantOK {
				t.Fatalf("parseHourInput(%q) ok = %v, want %v", tc.input, ok, tc.wantOK)
			}
			if ok && hour != tc.wantHour {
				t.Fatalf("parseHourInput(%q) hour = %d, want %d", tc.input, hour, tc.wantHour)
			}
		})
	}
}

func TestParseMinuteInput(t *testing.T) {
	cases := []struct {
		name       string
		input      string
		wantMinute int
		wantOK     bool
	}{
		{"valid minute", "35", 35, true},
		{"zero", "00", 0, true},
		{"last valid minute", "59", 59, true},
		{"single digit is valid", "5", 5, true},
		{"single zero is valid", "0", 0, true},
		{"out of range", "78", 0, false},
		{"just past the range", "60", 0, false},
		{"empty string", "", 0, false},
		{"three digits is rejected", "123", 0, false},
		{"non-numeric text", "ab", 0, false},
		{"signed value is rejected", "-5", 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			minute, ok := parseMinuteInput(tc.input)
			if ok != tc.wantOK {
				t.Fatalf("parseMinuteInput(%q) ok = %v, want %v", tc.input, ok, tc.wantOK)
			}
			if ok && minute != tc.wantMinute {
				t.Fatalf("parseMinuteInput(%q) minute = %d, want %d", tc.input, minute, tc.wantMinute)
			}
		})
	}
}

// TestNewDateTimePickerAcceptsUnpaddedHourAndMinute covers the user's
// report (2026-07-23) that typing "1" into the hour field was flagged
// invalid: an unpadded hour/minute is legitimate input and must be accepted
// and committed, without forcing the user to type the "01" form.
func TestNewDateTimePickerAcceptsUnpaddedHourAndMinute(t *testing.T) {
	test.NewApp()

	initial := time.Date(2026, time.July, 23, 10, 20, 0, 0, time.UTC)

	var captured time.Time
	dtp := NewDateTimePicker(initial, time.Monday, func(t time.Time, ok bool) {
		captured = t
	})

	hourInput, minuteInput := findTimeInputs(t, dtp)

	hourInput.SetText("1")
	minuteInput.SetText("5")

	if err := hourInput.Validate(); err != nil {
		t.Fatalf("hourInput.Validate() with \"1\" = %v, want nil", err)
	}
	if err := minuteInput.Validate(); err != nil {
		t.Fatalf("minuteInput.Validate() with \"5\" = %v, want nil", err)
	}
	if err := dtp.Validate(); err != nil {
		t.Fatalf("dtp.Validate() with unpadded time = %v, want nil", err)
	}

	dtp.OnActioned(true)

	if captured.Hour() != 1 || captured.Minute() != 5 {
		t.Fatalf("captured time = %s, want hour=1 minute=5", captured.Format("15:04"))
	}
}

// TestNewDateTimePickerRejectsOutOfRangeHourAndMinute guards against the
// exact bug reported by the user (2026-07-23): typing an hour of "66" or a
// minute of "78" must not be silently reinterpreted as some other valid
// value (previously "66" -> 06, "78" -> 8) — it must be rejected, leaving
// the committed time unchanged, and the field visually flagged invalid.
func TestNewDateTimePickerRejectsOutOfRangeHourAndMinute(t *testing.T) {
	test.NewApp()

	initial := time.Date(2026, time.July, 23, 10, 20, 0, 0, time.UTC)

	var captured time.Time
	dtp := NewDateTimePicker(initial, time.Monday, func(t time.Time, ok bool) {
		captured = t
	})

	hourInput, minuteInput := findTimeInputs(t, dtp)

	hourInput.SetText("66")
	minuteInput.SetText("78")

	if err := hourInput.Validate(); err == nil {
		t.Fatalf("hourInput.Validate() with \"66\" = nil, want an error")
	}
	if err := minuteInput.Validate(); err == nil {
		t.Fatalf("minuteInput.Validate() with \"78\" = nil, want an error")
	}

	dtp.OnActioned(true)

	if captured.Hour() != 10 || captured.Minute() != 20 {
		t.Fatalf(
			"captured time = %s, want the unchanged initial hour=10 minute=20",
			captured.Format("15:04"),
		)
	}
}

func TestNewDateTimePickerUsesTranslatedTimeAndNow(t *testing.T) {
	test.NewApp()

	translations := `{"datepicker.time": "Hora", "datepicker.now": "Ahora", "datepicker.month.march": "marzo"}`
	if err := lang.AddTranslationsForLocale([]byte(translations), lang.SystemLocale()); err != nil {
		t.Fatal(err)
	}

	picker := NewDateTimePicker(time.Now(), time.Monday, func(time.Time, bool) {})

	window := test.NewWindow(picker)
	defer window.Close()

	found := map[string]bool{}

	for _, object := range test.LaidOutObjects(picker) {
		switch typed := object.(type) {
		case *widget.Button:
			found[typed.Text] = true
		case *canvas.Text:
			found[typed.Text] = true
		}
	}

	for _, want := range []string{"Hora", "Ahora"} {
		if !found[want] {
			t.Errorf("%q is not shown; found %v", want, found)
		}
	}

	// Changing the date from the widget keeps the month translated.
	picker.updateSelects(time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC))

	for _, object := range test.LaidOutObjects(picker) {
		if combo, ok := object.(*widget.Select); ok && combo.Selected != "marzo" {
			t.Errorf("month = %q, want %q", combo.Selected, "marzo")
		}
	}
}

// Picking a day keeps the time already typed: the buttons were drawn with the previous one.
func TestNewDateTimePickerKeepsTheTypedTimeWhenPickingADay(t *testing.T) {
	test.NewApp()

	// July 2026 starts on a Wednesday: the grid also shows the 29th of June and the 1st of August.
	initial := time.Date(2026, time.July, 23, 18, 30, 45, 7, time.UTC)

	for _, tc := range []struct {
		name, button string
		want         time.Time
	}{
		{"this month", "27", time.Date(2026, time.July, 27, 9, 0, 0, 0, time.UTC)},
		{"previous month", "29", time.Date(2026, time.June, 29, 9, 0, 0, 0, time.UTC)},
		{"next month", "1", time.Date(2026, time.August, 1, 9, 0, 0, 0, time.UTC)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var picked time.Time

			picker := NewDateTimePicker(initial, time.Monday, func(when time.Time, _ bool) { picked = when })

			hourInput, minuteInput := findTimeInputs(t, picker)
			hourInput.SetText("09")
			minuteInput.SetText("00")

			for _, object := range test.LaidOutObjects(picker) {
				if button, ok := object.(*widget.Button); ok && button.Text == tc.button {
					test.Tap(button)

					break
				}
			}

			picker.OnActioned(true)

			if !picked.Equal(tc.want) {
				t.Errorf("picked = %s, want %s", picked, tc.want)
			}
		})
	}
}
