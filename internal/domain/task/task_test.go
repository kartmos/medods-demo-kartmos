package task_test

import (
	"testing"
	"time"

	task "example.com/taskservice/internal/domain/task"
)

func date(y, m, d int) time.Time {
	return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
}

func TestValidateWday(t *testing.T) {
	cases := []struct {
		mask  int32
		valid bool
	}{
		{0, false},
		{1, true},    // только понедельник
		{127, true},  // все 7 дней
		{128, false}, // bit 7 установлен — невалидно
		{-1, false},
	}
	for _, c := range cases {
		got := task.ValidateWday(c.mask)
		if got != c.valid {
			t.Errorf("ValidateWday(%d) = %v, want %v", c.mask, got, c.valid)
		}
	}
}

func TestValidateMday(t *testing.T) {
	cases := []struct {
		mask  int32
		valid bool
		desc  string
	}{
		{0, false, "zero"},
		{1, true, "bit 0 = day 1"},
		{1 << 30, true, "bit 30 = day 31"},
		{-1, false, "negative (bit 31 set)"},
		{-2147483648, false, "only bit 31 set"},
	}
	for _, c := range cases {
		got := task.ValidateMday(c.mask)
		if got != c.valid {
			t.Errorf("ValidateMday(%d) [%s] = %v, want %v", c.mask, c.desc, got, c.valid)
		}
	}
}

func TestMatchesDate_Daily_NoMask(t *testing.T) {
	tmpl := &task.Task{Repeatable: task.RepeatableDaily}
	for _, d := range []time.Time{date(2026, 4, 1), date(2026, 4, 15), date(2026, 4, 30)} {
		if !task.MatchesDate(tmpl, d) {
			t.Errorf("daily (no mday) should match %v", d)
		}
	}
}

func TestMatchesDate_Daily_WithMask(t *testing.T) {
	// Биты 0 и 2 = дни 1 и 3.
	mday := int32(0b101)
	tmpl := &task.Task{Repeatable: task.RepeatableDaily, ScheduleMday: &mday}

	if !task.MatchesDate(tmpl, date(2026, 4, 1)) {
		t.Error("should match day 1")
	}
	if task.MatchesDate(tmpl, date(2026, 4, 2)) {
		t.Error("should not match day 2")
	}
	if !task.MatchesDate(tmpl, date(2026, 4, 3)) {
		t.Error("should match day 3")
	}
}

func TestMatchesDate_Weekly(t *testing.T) {
	// bit 0 = понедельник, bit 4 = пятница.
	wday := int32(0b10001)
	tmpl := &task.Task{Repeatable: task.RepeatableWeekly, ScheduleWday: &wday}

	mon := date(2026, 4, 13) // понедельник
	fri := date(2026, 4, 17) // пятница
	wed := date(2026, 4, 15) // среда

	if !task.MatchesDate(tmpl, mon) {
		t.Error("should match Monday")
	}
	if !task.MatchesDate(tmpl, fri) {
		t.Error("should match Friday")
	}
	if task.MatchesDate(tmpl, wed) {
		t.Error("should not match Wednesday")
	}
}

func TestMatchesDate_Monthly(t *testing.T) {
	// bit 14 = день 15, bit 0 = день 1.
	mday := int32(1 | (1 << 14))
	tmpl := &task.Task{Repeatable: task.RepeatableMonthly, ScheduleMday: &mday}

	if !task.MatchesDate(tmpl, date(2026, 4, 1)) {
		t.Error("should match 1st")
	}
	if !task.MatchesDate(tmpl, date(2026, 4, 15)) {
		t.Error("should match 15th")
	}
	if task.MatchesDate(tmpl, date(2026, 4, 10)) {
		t.Error("should not match 10th")
	}
}
