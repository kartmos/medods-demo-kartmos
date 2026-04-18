package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Repeatable string

const (
	RepeatableNone    Repeatable = "none"
	RepeatableDaily   Repeatable = "daily"
	RepeatableWeekly  Repeatable = "weekly"
	RepeatableMonthly Repeatable = "monthly"
)

type Task struct {
	ID           int64
	ParentID     *int64
	Title        string
	Description  string
	Status       Status
	ScheduleWday *int32
	ScheduleMday *int32
	Deadline     *time.Time
	Repeatable   Repeatable
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// TaskListItem описывает элемент ответа для списка за период, включая виртуальные экземпляры.
type TaskListItem struct {
	ID             *int64
	ParentID       *int64
	SourceTaskID   int64
	Virtual        bool
	OccurrenceDate *time.Time
	Title          string
	Description    string
	Status         Status
	Deadline       *time.Time
	Repeatable     Repeatable
	CreatedAt      *time.Time
	UpdatedAt      *time.Time
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

func (r Repeatable) Valid() bool {
	switch r {
	case RepeatableNone, RepeatableDaily, RepeatableWeekly, RepeatableMonthly:
		return true
	default:
		return false
	}
}

// ValidateWday проверяет, что используются только биты 0..6 (Пн..Вс).
func ValidateWday(mask int32) bool {
	return mask >= 1 && (mask&^int32(0x7F)) == 0
}

// ValidateMday проверяет, что используются только биты 0..30 (дни 1..31).
// Бит 31 сделал бы int32 отрицательным, поэтому mask >= 1 означает только биты 0..30.
func ValidateMday(mask int32) bool {
	return mask >= 1
}

// WdayBit возвращает индекс бита в маске для дня недели.
// Пн=bit0, Вт=bit1, ..., Вс=bit6.
func WdayBit(d time.Time) uint {
	w := d.Weekday()

	if w == time.Sunday {
		return 6
	}

	return uint(w - 1)
}

// MdayBit возвращает индекс бита в маске для дня месяца (1-based -> 0-indexed).
func MdayBit(d time.Time) uint {
	return uint(d.Day() - 1)
}

// MatchesDate возвращает true, если дата попадает в расписание шаблона.
func MatchesDate(t *Task, d time.Time) bool {
	switch t.Repeatable {
	case RepeatableDaily:
		if t.ScheduleMday == nil {
			return true
		}
		return (*t.ScheduleMday>>MdayBit(d))&1 == 1
	case RepeatableWeekly:
		if t.ScheduleWday == nil {
			return false
		}
		return (*t.ScheduleWday>>WdayBit(d))&1 == 1
	case RepeatableMonthly:
		if t.ScheduleMday == nil {
			return false
		}
		return (*t.ScheduleMday>>MdayBit(d))&1 == 1
	default:
		return false
	}
}
