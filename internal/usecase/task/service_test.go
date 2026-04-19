package task_test

import (
	"context"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

// mockRepo — минимальный in-memory mock.
type mockRepo struct {
	tasks    []taskdomain.Task
	nextID   int64
	upserted *taskdomain.Task
}

func (m *mockRepo) Create(_ context.Context, t *taskdomain.Task) (*taskdomain.Task, error) {
	m.nextID++
	t.ID = m.nextID
	m.tasks = append(m.tasks, *t)
	return t, nil
}
func (m *mockRepo) GetByID(_ context.Context, id int64) (*taskdomain.Task, error) {
	for i := range m.tasks {
		if m.tasks[i].ID == id {
			return &m.tasks[i], nil
		}
	}
	return nil, taskdomain.ErrNotFound
}
func (m *mockRepo) Update(_ context.Context, t *taskdomain.Task) (*taskdomain.Task, error) {
	for i := range m.tasks {
		if m.tasks[i].ID == t.ID {
			m.tasks[i] = *t
			return &m.tasks[i], nil
		}
	}
	return t, nil
}
func (m *mockRepo) Delete(_ context.Context, _ int64) error           { return nil }
func (m *mockRepo) List(_ context.Context) ([]taskdomain.Task, error) { return m.tasks, nil }

// ListForPeriod повторяет поведение нового repo: возвращает задачи, у которых deadline::date в [from,to].
func (m *mockRepo) ListForPeriod(_ context.Context, from, to time.Time) ([]taskdomain.Task, error) {
	var result []taskdomain.Task
	for _, t := range m.tasks {
		if t.Deadline == nil {
			continue
		}
		dl := t.Deadline.UTC().Truncate(24 * time.Hour)
		if !dl.Before(from) && !dl.After(to) {
			result = append(result, t)
		}
	}
	return result, nil
}
func (m *mockRepo) ListTemplates(_ context.Context) ([]taskdomain.Task, error) {
	var result []taskdomain.Task
	for _, t := range m.tasks {
		if t.Repeatable != taskdomain.RepeatableNone && t.ParentID == nil {
			result = append(result, t)
		}
	}
	return result, nil
}
func (m *mockRepo) UpsertOccurrence(_ context.Context, t *taskdomain.Task) (*taskdomain.Task, error) {
	if t.Deadline != nil {
		occDate := t.Deadline.UTC().Truncate(24 * time.Hour)
		for i := range m.tasks {
			existing := &m.tasks[i]
			if existing.ParentID != nil && t.ParentID != nil &&
				*existing.ParentID == *t.ParentID &&
				existing.Deadline != nil &&
				existing.Deadline.UTC().Truncate(24*time.Hour).Equal(occDate) {
				existing.Title = t.Title
				existing.Description = t.Description
				existing.Status = t.Status
				existing.Deadline = t.Deadline
				m.upserted = existing
				return existing, nil
			}
		}
	}
	m.nextID++
	t.ID = m.nextID
	m.upserted = t
	m.tasks = append(m.tasks, *t)
	return t, nil
}

func newDate(y, mo, d int) time.Time {
	return time.Date(y, time.Month(mo), d, 0, 0, 0, 0, time.UTC)
}

func ptr32(v int32) *int32           { return &v }
func ptrTime(t time.Time) *time.Time { return &t }

// TestCreateValidation_NoneAllowsNilDeadline проверяет обратную совместимость: старый клиент может не передавать deadline.
func TestCreateValidation_NoneAllowsNilDeadline(t *testing.T) {
	svc := taskusecase.NewService(&mockRepo{nextID: 0})
	_, err := svc.Create(context.Background(), taskusecase.CreateInput{
		Title:      "test",
		Status:     taskdomain.StatusNew,
		Repeatable: taskdomain.RepeatableNone,
	})
	if err != nil {
		t.Fatalf("expected no error for missing deadline on none task (backward compat), got: %v", err)
	}
}

// TestCreateValidation_WeeklyRequiresDeadline проверяет, что weekly-задачам нужен deadline.
func TestCreateValidation_WeeklyRequiresDeadline(t *testing.T) {
	svc := taskusecase.NewService(&mockRepo{nextID: 0})
	_, err := svc.Create(context.Background(), taskusecase.CreateInput{
		Title:        "test",
		Status:       taskdomain.StatusNew,
		Repeatable:   taskdomain.RepeatableWeekly,
		ScheduleWday: ptr32(1),
		// Deadline намеренно nil.
	})
	if err == nil {
		t.Fatal("expected error for missing deadline on weekly task")
	}
}

// TestCreateValidation_WeeklyRequiresWday проверяет, что weekly-задачам нужен schedule_wday.
func TestCreateValidation_WeeklyRequiresWday(t *testing.T) {
	svc := taskusecase.NewService(&mockRepo{nextID: 0})
	dl := time.Date(2026, 4, 18, 10, 0, 0, 0, time.UTC)
	_, err := svc.Create(context.Background(), taskusecase.CreateInput{
		Title:      "test",
		Status:     taskdomain.StatusNew,
		Repeatable: taskdomain.RepeatableWeekly,
		Deadline:   &dl,
		// ScheduleWday намеренно nil.
	})
	if err == nil {
		t.Fatal("expected error for missing schedule_wday on weekly task")
	}
}

// TestCreateValidation_InvalidWday проверяет валидацию битовой маски.
func TestCreateValidation_InvalidWday(t *testing.T) {
	svc := taskusecase.NewService(&mockRepo{nextID: 0})
	dl := time.Date(2026, 4, 18, 10, 0, 0, 0, time.UTC)
	_, err := svc.Create(context.Background(), taskusecase.CreateInput{
		Title:        "test",
		Status:       taskdomain.StatusNew,
		Repeatable:   taskdomain.RepeatableWeekly,
		Deadline:     &dl,
		ScheduleWday: ptr32(128), // bit 7 — невалидный
	})
	if err == nil {
		t.Fatal("expected error for out-of-range wday bits")
	}
}

// TestCreateValidation_DailyRequiresDeadline проверяет, что daily-задачам нужен deadline.
func TestCreateValidation_DailyRequiresDeadline(t *testing.T) {
	svc := taskusecase.NewService(&mockRepo{nextID: 0})
	_, err := svc.Create(context.Background(), taskusecase.CreateInput{
		Title:      "test",
		Status:     taskdomain.StatusNew,
		Repeatable: taskdomain.RepeatableDaily,
	})
	if err == nil {
		t.Fatal("expected error for missing deadline on daily task")
	}
}

// TestListForPeriod_TemplateShownOnDeadlineDate проверяет, что шаблон отображается как virtual=false в дату deadline.
func TestListForPeriod_TemplateShownOnDeadlineDate(t *testing.T) {
	repo := &mockRepo{nextID: 1}
	svc := taskusecase.NewService(repo)

	// Weekly-шаблон: deadline = 2026-04-18 (суббота), расписание = вторник.
	wday := int32(0b00010) // Вторник = bit 1
	dl := time.Date(2026, 4, 18, 10, 0, 0, 0, time.UTC)
	repo.tasks = []taskdomain.Task{
		{ID: 1, Repeatable: taskdomain.RepeatableWeekly, ScheduleWday: &wday, Deadline: &dl, Title: "Weekly task", Status: taskdomain.StatusNew},
	}

	// Период включает 2026-04-18.
	from := newDate(2026, 4, 18)
	to := newDate(2026, 4, 18)

	items, err := svc.ListForPeriod(context.Background(), from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item for template on its deadline date, got %d", len(items))
	}
	if items[0].Virtual {
		t.Error("template on its deadline date must be virtual=false")
	}
	if items[0].ID == nil || *items[0].ID != 1 {
		t.Errorf("expected template id=1, got %v", items[0].ID)
	}
}

// TestListForPeriod_NoVirtualOnOrBeforeDeadline проверяет, что до/на deadline шаблона нет виртуальных повторов.
func TestListForPeriod_NoVirtualOnOrBeforeDeadline(t *testing.T) {
	repo := &mockRepo{nextID: 1}
	svc := taskusecase.NewService(repo)

	wday := int32(0b00010)                              // Вторник
	dl := time.Date(2026, 4, 18, 10, 0, 0, 0, time.UTC) // Суббота
	repo.tasks = []taskdomain.Task{
		{ID: 1, Repeatable: taskdomain.RepeatableWeekly, ScheduleWday: &wday, Deadline: &dl, Title: "Weekly task", Status: taskdomain.StatusNew},
	}

	// Период — полная неделя до даты deadline включительно: 2026-04-13..2026-04-18.
	from := newDate(2026, 4, 13)
	to := newDate(2026, 4, 18)

	items, err := svc.ListForPeriod(context.Background(), from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, item := range items {
		if item.Virtual {
			t.Errorf("no virtual occurrences expected before/on deadline date, got one with deadline=%v", item.Deadline)
		}
	}
}

// TestListForPeriod_VirtualOccurrencesAfterDeadline проверяет, что виртуальные повторы появляются только после deadline шаблона.
func TestListForPeriod_VirtualOccurrencesAfterDeadline(t *testing.T) {
	repo := &mockRepo{nextID: 1}
	svc := taskusecase.NewService(repo)

	// Шаблон: deadline = 2026-04-18 (суббота), расписание = вторник (bit 1).
	wday := int32(0b00010) // Вторник
	dl := time.Date(2026, 4, 18, 10, 0, 0, 0, time.UTC)
	repo.tasks = []taskdomain.Task{
		{ID: 1, Repeatable: taskdomain.RepeatableWeekly, ScheduleWday: &wday, Deadline: &dl, Title: "Weekly task", Status: taskdomain.StatusNew},
	}

	// Период после deadline: 2026-04-19..2026-04-25, первый вторник — 2026-04-21.
	from := newDate(2026, 4, 19)
	to := newDate(2026, 4, 25)

	items, err := svc.ListForPeriod(context.Background(), from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	virtuals := 0
	for _, item := range items {
		if item.Virtual {
			virtuals++
		}
	}
	if virtuals != 1 {
		t.Errorf("expected 1 virtual occurrence (Tuesday 2026-04-21), got %d", virtuals)
	}
}

// TestListForPeriod_VirtualOccurrences проверяет виртуальные экземпляры для Monday-шаблона.
func TestListForPeriod_VirtualOccurrences(t *testing.T) {
	repo := &mockRepo{nextID: 1}
	svc := taskusecase.NewService(repo)

	// Шаблон: deadline = 2026-04-06 (понедельник, до тестового периода), расписание = понедельник.
	wday := int32(1) // Бит понедельника
	dl := time.Date(2026, 4, 6, 9, 0, 0, 0, time.UTC)
	repo.tasks = []taskdomain.Task{
		{ID: 1, Repeatable: taskdomain.RepeatableWeekly, ScheduleWday: &wday, Deadline: &dl, Title: "Weekly Monday", Status: taskdomain.StatusNew},
	}

	// Неделя 2026-04-13 (понедельник)..2026-04-19 (воскресенье), после deadline шаблона.
	from := newDate(2026, 4, 13)
	to := newDate(2026, 4, 19)

	items, err := svc.ListForPeriod(context.Background(), from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	virtuals := 0
	for _, item := range items {
		if item.Virtual {
			virtuals++
		}
	}
	if virtuals != 1 {
		t.Errorf("expected 1 virtual occurrence (Monday), got %d", virtuals)
	}
}

// TestListForPeriod_VirtualOccurrenceStartsNew проверяет, что будущий виртуальный повтор
// не наследует status шаблона. Иначе закрытие текущей repeatable-задачи закрывает все будущие.
func TestListForPeriod_VirtualOccurrenceStartsNew(t *testing.T) {
	repo := &mockRepo{nextID: 1}
	svc := taskusecase.NewService(repo)

	wday := int32(1) // Понедельник
	dl := time.Date(2026, 4, 6, 9, 0, 0, 0, time.UTC)
	repo.tasks = []taskdomain.Task{
		{ID: 1, Repeatable: taskdomain.RepeatableWeekly, ScheduleWday: &wday, Deadline: &dl, Title: "Weekly", Status: taskdomain.StatusDone},
	}

	from := newDate(2026, 4, 13)
	to := newDate(2026, 4, 13)

	items, err := svc.ListForPeriod(context.Background(), from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 virtual occurrence, got %d", len(items))
	}
	if !items[0].Virtual {
		t.Fatal("expected generated item to be virtual")
	}
	if items[0].Status != taskdomain.StatusNew {
		t.Errorf("virtual occurrence status = %q, want %q", items[0].Status, taskdomain.StatusNew)
	}
}

// TestListForPeriod_NoDuplicateWhenMaterialized проверяет, что materialized override подавляет virtual.
func TestListForPeriod_NoDuplicateWhenMaterialized(t *testing.T) {
	repo := &mockRepo{nextID: 2}
	svc := taskusecase.NewService(repo)

	parentID := int64(1)
	wday := int32(1) // Понедельник
	// Deadline шаблона в прошлом, поэтому virtual на понедельник 2026-04-13 был бы сгенерирован.
	tmplDl := time.Date(2026, 4, 6, 9, 0, 0, 0, time.UTC)
	// Материализованный экземпляр на 2026-04-13.
	matDl := time.Date(2026, 4, 13, 9, 0, 0, 0, time.UTC)

	repo.tasks = []taskdomain.Task{
		{ID: 1, Repeatable: taskdomain.RepeatableWeekly, ScheduleWday: &wday, Deadline: &tmplDl, Title: "Weekly", Status: taskdomain.StatusNew},
		{ID: 2, ParentID: &parentID, Deadline: &matDl, Title: "Override", Repeatable: taskdomain.RepeatableNone, Status: taskdomain.StatusDone},
	}

	from := newDate(2026, 4, 13)
	to := newDate(2026, 4, 13)

	items, err := svc.ListForPeriod(context.Background(), from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, item := range items {
		if item.Virtual {
			t.Errorf("expected no virtual occurrence when materialized exists, but got one")
		}
	}
	if len(items) != 1 {
		t.Errorf("expected exactly 1 item (materialized), got %d", len(items))
	}
}

// TestCreateOccurrence_RequiresDeadline проверяет, что deadline обязателен при parent_id.
func TestCreateOccurrence_RequiresDeadline(t *testing.T) {
	repo := &mockRepo{nextID: 1}
	svc := taskusecase.NewService(repo)
	wday := int32(1)
	dl := time.Date(2026, 4, 6, 9, 0, 0, 0, time.UTC)
	repo.tasks = []taskdomain.Task{
		{ID: 1, Repeatable: taskdomain.RepeatableWeekly, ScheduleWday: &wday, Deadline: &dl, Title: "Weekly", Status: taskdomain.StatusNew},
	}

	parentID := int64(1)
	_, err := svc.Create(context.Background(), taskusecase.CreateInput{
		ParentID: &parentID,
		Title:    "Occurrence",
		Status:   taskdomain.StatusNew,
		// Deadline намеренно nil.
	})
	if err == nil {
		t.Fatal("expected error when deadline is nil")
	}
}

// TestCreateOccurrence_RejectsNonMatchingDate проверяет валидацию расписания.
func TestCreateOccurrence_RejectsNonMatchingDate(t *testing.T) {
	repo := &mockRepo{nextID: 1}
	svc := taskusecase.NewService(repo)
	wday := int32(1) // Только понедельник
	dl := time.Date(2026, 4, 6, 9, 0, 0, 0, time.UTC)
	repo.tasks = []taskdomain.Task{
		{ID: 1, Repeatable: taskdomain.RepeatableWeekly, ScheduleWday: &wday, Deadline: &dl, Title: "Weekly", Status: taskdomain.StatusNew},
	}

	// 2026-04-14 — вторник, не должен подходить под шаблон только для понедельника.
	tuesday := time.Date(2026, 4, 14, 10, 0, 0, 0, time.UTC)
	parentID := int64(1)
	_, err := svc.Create(context.Background(), taskusecase.CreateInput{
		ParentID: &parentID,
		Deadline: &tuesday,
		Status:   taskdomain.StatusNew,
	})
	if err == nil {
		t.Fatal("expected error for non-matching date")
	}
}

// TestCreateOccurrence_InvalidStatus проверяет, что невалидный status возвращает ошибку.
func TestCreateOccurrence_InvalidStatus(t *testing.T) {
	repo := &mockRepo{nextID: 1}
	svc := taskusecase.NewService(repo)
	wday := int32(1) // Понедельник
	dl := time.Date(2026, 4, 6, 9, 0, 0, 0, time.UTC)
	repo.tasks = []taskdomain.Task{
		{ID: 1, Repeatable: taskdomain.RepeatableWeekly, ScheduleWday: &wday, Deadline: &dl, Title: "Weekly", Status: taskdomain.StatusNew},
	}

	monday := time.Date(2026, 4, 13, 10, 0, 0, 0, time.UTC)
	parentID := int64(1)
	_, err := svc.Create(context.Background(), taskusecase.CreateInput{
		ParentID: &parentID,
		Deadline: &monday,
		Status:   taskdomain.Status("invalid_status"),
	})
	if err == nil {
		t.Fatal("expected error for invalid status")
	}
}

// TestCreateOccurrence_UpsertNoDuplicate проверяет, что тот же parent+date обновляется, а не дублируется.
func TestCreateOccurrence_UpsertNoDuplicate(t *testing.T) {
	repo := &mockRepo{nextID: 1}
	svc := taskusecase.NewService(repo)
	wday := int32(1) // Понедельник
	dl := time.Date(2026, 4, 6, 9, 0, 0, 0, time.UTC)
	repo.tasks = []taskdomain.Task{
		{ID: 1, Repeatable: taskdomain.RepeatableWeekly, ScheduleWday: &wday, Deadline: &dl, Title: "Weekly", Status: taskdomain.StatusNew},
	}

	monday := time.Date(2026, 4, 13, 10, 0, 0, 0, time.UTC)
	parentID := int64(1)
	_, err := svc.Create(context.Background(), taskusecase.CreateInput{
		ParentID: &parentID,
		Deadline: &monday,
		Status:   taskdomain.StatusNew,
	})
	if err != nil {
		t.Fatalf("first upsert failed: %v", err)
	}
	countAfterFirst := len(repo.tasks)

	monday2 := time.Date(2026, 4, 13, 10, 0, 0, 0, time.UTC)
	_, err = svc.Create(context.Background(), taskusecase.CreateInput{
		ParentID: &parentID,
		Deadline: &monday2,
		Status:   taskdomain.StatusDone,
		Title:    "Updated title",
	})
	if err != nil {
		t.Fatalf("second upsert failed: %v", err)
	}

	if len(repo.tasks) != countAfterFirst {
		t.Errorf("expected no new task on duplicate upsert, count: %d -> %d", countAfterFirst, len(repo.tasks))
	}
}

// TestUpdate_PreservesScheduleAndDeadline проверяет, что PUT не стирает маски расписания и deadline.
func TestUpdate_PreservesScheduleAndDeadline(t *testing.T) {
	repo := &mockRepo{nextID: 1}
	svc := taskusecase.NewService(repo)
	wday := int32(0b10001) // Пн+Пт
	dl := time.Date(2026, 4, 13, 9, 0, 0, 0, time.UTC)
	repo.tasks = []taskdomain.Task{
		{ID: 1, Repeatable: taskdomain.RepeatableWeekly, ScheduleWday: &wday, Deadline: &dl, Title: "Weekly", Status: taskdomain.StatusNew},
	}

	updated, err := svc.Update(context.Background(), 1, taskusecase.UpdateInput{
		Title:  "New title",
		Status: taskdomain.StatusInProgress,
		// ScheduleWday и Deadline намеренно пропущены.
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	if updated.ScheduleWday == nil || *updated.ScheduleWday != wday {
		t.Errorf("schedule_wday was lost: got %v, want %d", updated.ScheduleWday, wday)
	}
	if updated.Deadline == nil || !updated.Deadline.Equal(dl) {
		t.Errorf("deadline was lost: got %v, want %v", updated.Deadline, dl)
	}
}

// TestCreateOccurrence_CreatesWithDeadline проверяет, что материализованный экземпляр получает deadline.
func TestCreateOccurrence_CreatesWithDeadline(t *testing.T) {
	repo := &mockRepo{nextID: 1}
	svc := taskusecase.NewService(repo)
	wday := int32(1) // Понедельник
	dl := time.Date(2026, 4, 6, 9, 0, 0, 0, time.UTC)
	repo.tasks = []taskdomain.Task{
		{ID: 1, Repeatable: taskdomain.RepeatableWeekly, ScheduleWday: &wday, Deadline: &dl, Title: "Weekly", Status: taskdomain.StatusNew},
	}

	monday := time.Date(2026, 4, 13, 10, 0, 0, 0, time.UTC)
	parentID := int64(1)
	task, err := svc.Create(context.Background(), taskusecase.CreateInput{
		ParentID: &parentID,
		Deadline: &monday,
		Status:   taskdomain.StatusNew,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if task.Deadline == nil {
		t.Error("materialized occurrence must have a deadline")
	}
	if task.ID == 0 {
		t.Error("materialized occurrence must have an ID")
	}
}

// TestListForPeriod_VirtualSuppressedByMaterializedDeadlineDate проверяет дедупликацию по parent_id+date(deadline).
func TestListForPeriod_VirtualSuppressedByMaterializedDeadlineDate(t *testing.T) {
	repo := &mockRepo{nextID: 2}
	svc := taskusecase.NewService(repo)

	parentID := int64(1)
	wday := int32(1) // Понедельник
	tmplDl := time.Date(2026, 4, 6, 9, 0, 0, 0, time.UTC)
	// Материализованный экземпляр с другим временем, но той же датой (2026-04-13).
	matDl := time.Date(2026, 4, 13, 15, 0, 0, 0, time.UTC)

	repo.tasks = []taskdomain.Task{
		{ID: 1, Repeatable: taskdomain.RepeatableWeekly, ScheduleWday: &wday, Deadline: &tmplDl, Title: "Weekly", Status: taskdomain.StatusNew},
		{ID: 2, ParentID: &parentID, Deadline: &matDl, Title: "Override", Repeatable: taskdomain.RepeatableNone, Status: taskdomain.StatusDone},
	}

	from := newDate(2026, 4, 13)
	to := newDate(2026, 4, 13)

	items, err := svc.ListForPeriod(context.Background(), from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, item := range items {
		if item.Virtual {
			t.Error("virtual occurrence should be suppressed when materialized exists for same date")
		}
	}
	if len(items) != 1 {
		t.Errorf("expected 1 item, got %d", len(items))
	}
}

// TestValidateMday_RejectsBitsOutside0to30 проверяет, что невалидные mday-маски отклоняются.
func TestValidateMday_RejectsBitsOutside0to30(t *testing.T) {
	svc := taskusecase.NewService(&mockRepo{nextID: 0})
	invalidMask := int32(-1) // bit 31 установлен (отрицательный int32)
	dl := time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC)
	_, err := svc.Create(context.Background(), taskusecase.CreateInput{
		Title:        "test",
		Status:       taskdomain.StatusNew,
		Repeatable:   taskdomain.RepeatableMonthly,
		Deadline:     &dl,
		ScheduleMday: &invalidMask,
	})
	if err == nil {
		t.Fatal("expected error for out-of-range mday bits")
	}
}

// TestListForPeriod_MaxInclusiveDatesAllowed проверяет, что ровно 366 включённых дат допустимо.
// 2026-01-01 .. 2027-01-01: delta=365 дней (2026 — не високосный), inclusive=366 — на границе допустимого.
func TestListForPeriod_MaxInclusiveDatesAllowed(t *testing.T) {
	svc := taskusecase.NewService(&mockRepo{})
	from := newDate(2026, 1, 1)
	to := newDate(2027, 1, 1) // 365 days delta → 366 inclusive dates (allowed)
	_, err := svc.ListForPeriod(context.Background(), from, to)
	if err != nil {
		t.Fatalf("expected no error for 366 inclusive dates, got: %v", err)
	}
}

// TestListForPeriod_TooLargePeriodRejected проверяет, что 367+ включённых дат отклоняется.
// 2000-01-01 .. 2001-01-01: 2000 — високосный год, delta=366 дней → inclusive=367 → отклонить.
func TestListForPeriod_TooLargePeriodRejected(t *testing.T) {
	svc := taskusecase.NewService(&mockRepo{})
	from := newDate(2000, 1, 1)
	to := newDate(2001, 1, 1) // 366 days delta (leap year 2000) → 367 inclusive dates → reject
	_, err := svc.ListForPeriod(context.Background(), from, to)
	if err == nil {
		t.Fatal("expected error for period exceeding 366 inclusive dates")
	}
}

// TestListForPeriod_DailyNoMdayMatchesEveryDay проверяет, что daily без schedule_mday попадает на каждый день периода.
func TestListForPeriod_DailyNoMdayMatchesEveryDay(t *testing.T) {
	repo := &mockRepo{nextID: 1}
	svc := taskusecase.NewService(repo)

	dl := time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC)
	repo.tasks = []taskdomain.Task{
		{ID: 1, Repeatable: taskdomain.RepeatableDaily, ScheduleMday: nil, Deadline: &dl, Title: "Daily task", Status: taskdomain.StatusNew},
	}

	from := newDate(2026, 4, 2)
	to := newDate(2026, 4, 4)

	items, err := svc.ListForPeriod(context.Background(), from, to)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	virtuals := 0
	for _, item := range items {
		if item.Virtual {
			virtuals++
		}
	}
	if virtuals != 3 {
		t.Errorf("expected 3 virtual occurrences (every day), got %d", virtuals)
	}
}

// Убеждаемся, что ptrTime используется (helper для будущих тестов).
var _ = ptrTime
