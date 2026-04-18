package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

const maxPeriodDays = 366

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	if input.ParentID != nil {
		return s.createMaterializedOccurrence(ctx, *input.ParentID, input)
	}

	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()
	model := &taskdomain.Task{
		Title:        normalized.Title,
		Description:  normalized.Description,
		Status:       normalized.Status,
		ScheduleWday: normalized.ScheduleWday,
		ScheduleMday: normalized.ScheduleMday,
		Deadline:     normalized.Deadline,
		Repeatable:   normalized.Repeatable,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	return s.repo.Create(ctx, model)
}

func (s *Service) createMaterializedOccurrence(ctx context.Context, parentID int64, input CreateInput) (*taskdomain.Task, error) {
	if parentID <= 0 {
		return nil, fmt.Errorf("%w: parent_id must be positive", ErrInvalidInput)
	}
	if input.Deadline == nil {
		return nil, fmt.Errorf("%w: deadline is required for materialized occurrence", ErrInvalidInput)
	}

	parent, err := s.repo.GetByID(ctx, parentID)
	if err != nil {
		return nil, err
	}
	if parent.Repeatable == taskdomain.RepeatableNone {
		return nil, fmt.Errorf("%w: parent task is not repeatable", ErrInvalidInput)
	}

	occDate := input.Deadline.UTC().Truncate(24 * time.Hour)
	if !taskdomain.MatchesDate(parent, occDate) {
		return nil, fmt.Errorf("%w: deadline date does not match parent schedule", ErrInvalidInput)
	}

	title := strings.TrimSpace(input.Title)
	if title == "" {
		title = parent.Title
	}
	description := input.Description
	if description == "" {
		description = parent.Description
	}
	status := input.Status
	if status == "" {
		status = parent.Status
	}
	if !status.Valid() {
		return nil, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	task := &taskdomain.Task{
		ParentID:    &parentID,
		Title:       title,
		Description: description,
		Status:      status,
		Deadline:    input.Deadline,
		Repeatable:  taskdomain.RepeatableNone,
	}
	return s.repo.UpsertOccurrence(ctx, task)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

// Update загружает существующую задачу и накладывает входные данные, чтобы не потерять расписание и deadline.
func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Слияние: сохраняем существующие значения, если входное значение пустое.
	if input.Repeatable == "" {
		input.Repeatable = existing.Repeatable
	}
	if input.Deadline == nil {
		input.Deadline = existing.Deadline
	}
	if input.ScheduleWday == nil {
		input.ScheduleWday = existing.ScheduleWday
	}
	if input.ScheduleMday == nil {
		input.ScheduleMday = existing.ScheduleMday
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:           id,
		Title:        normalized.Title,
		Description:  normalized.Description,
		Status:       normalized.Status,
		ScheduleWday: normalized.ScheduleWday,
		ScheduleMday: normalized.ScheduleMday,
		Deadline:     normalized.Deadline,
		Repeatable:   normalized.Repeatable,
		UpdatedAt:    s.now(),
	}
	return s.repo.Update(ctx, model)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func (s *Service) ListForPeriod(ctx context.Context, from, to time.Time) ([]taskdomain.TaskListItem, error) {
	from = from.UTC().Truncate(24 * time.Hour)
	to = to.UTC().Truncate(24 * time.Hour)

	if to.Before(from) {
		return nil, fmt.Errorf("%w: 'to' must be >= 'from'", ErrInvalidInput)
	}
	if int(to.Sub(from).Hours()/24) >= maxPeriodDays {
		return nil, fmt.Errorf("%w: period exceeds maximum of %d days", ErrInvalidInput, maxPeriodDays)
	}

	realTasks, err := s.repo.ListForPeriod(ctx, from, to)
	if err != nil {
		return nil, err
	}
	templates, err := s.repo.ListTemplates(ctx)
	if err != nil {
		return nil, err
	}

	// Собираем набор для дедупликации: "parentID:YYYY-MM-DD" по parent_id + deadline::date.
	materializedKeys := make(map[string]bool, len(realTasks))
	for _, t := range realTasks {
		if t.ParentID != nil && t.Deadline != nil {
			key := fmt.Sprintf("%d:%s", *t.ParentID, t.Deadline.UTC().Format("2006-01-02"))
			materializedKeys[key] = true
		}
	}

	items := make([]taskdomain.TaskListItem, 0, len(realTasks)+len(templates)*7)
	for _, t := range realTasks {
		items = append(items, taskToListItem(t))
	}

	// Генерируем виртуальные экземпляры по шаблонам только для дат строго после template.deadline::date.
	for i := range templates {
		tmpl := &templates[i]
		if tmpl.Deadline == nil {
			continue
		}
		startDate := tmpl.Deadline.UTC().Truncate(24 * time.Hour)
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			if !d.After(startDate) {
				continue // повторы генерируются только после первой реальной даты шаблона
			}
			if !taskdomain.MatchesDate(tmpl, d) {
				continue
			}
			key := fmt.Sprintf("%d:%s", tmpl.ID, d.Format("2006-01-02"))
			if materializedKeys[key] {
				continue
			}
			items = append(items, virtualOccurrence(tmpl, d))
		}
	}

	return items, nil
}

func taskToListItem(t taskdomain.Task) taskdomain.TaskListItem {
	createdAt := t.CreatedAt
	updatedAt := t.UpdatedAt
	sourceID := t.ID
	if t.ParentID != nil {
		sourceID = *t.ParentID
	}
	// Вычисляем occurrence_date из deadline для материализованных экземпляров.
	var od *time.Time
	if t.ParentID != nil && t.Deadline != nil {
		d := t.Deadline.UTC().Truncate(24 * time.Hour)
		od = &d
	}
	return taskdomain.TaskListItem{
		ID:             &t.ID,
		ParentID:       t.ParentID,
		SourceTaskID:   sourceID,
		Virtual:        false,
		OccurrenceDate: od,
		Title:          t.Title,
		Description:    t.Description,
		Status:         t.Status,
		Deadline:       t.Deadline,
		Repeatable:     t.Repeatable,
		CreatedAt:      &createdAt,
		UpdatedAt:      &updatedAt,
	}
}

func virtualOccurrence(tmpl *taskdomain.Task, d time.Time) taskdomain.TaskListItem {
	var deadline *time.Time
	if tmpl.Deadline != nil {
		td := *tmpl.Deadline
		combined := time.Date(d.Year(), d.Month(), d.Day(), td.Hour(), td.Minute(), td.Second(), td.Nanosecond(), td.Location())
		deadline = &combined
	}
	od := d
	return taskdomain.TaskListItem{
		ID:             nil,
		ParentID:       &tmpl.ID,
		SourceTaskID:   tmpl.ID,
		Virtual:        true,
		OccurrenceDate: &od,
		Title:          tmpl.Title,
		Description:    tmpl.Description,
		Status:         taskdomain.StatusNew,
		Deadline:       deadline,
		Repeatable:     tmpl.Repeatable,
		CreatedAt:      nil,
		UpdatedAt:      nil,
	}
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}
	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}
	if input.Repeatable == "" {
		input.Repeatable = taskdomain.RepeatableNone
	}
	if !input.Repeatable.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid repeatable value", ErrInvalidInput)
	}

	switch input.Repeatable {
	case taskdomain.RepeatableNone:
		// deadline is optional for backward compatibility with old clients
		input.ScheduleWday = nil
		input.ScheduleMday = nil
	case taskdomain.RepeatableWeekly:
		if input.Deadline == nil {
			return CreateInput{}, fmt.Errorf("%w: deadline is required for weekly tasks (start date + base time)", ErrInvalidInput)
		}
		if input.ScheduleWday == nil {
			return CreateInput{}, fmt.Errorf("%w: schedule_wday is required for weekly tasks", ErrInvalidInput)
		}
		if !taskdomain.ValidateWday(*input.ScheduleWday) {
			return CreateInput{}, fmt.Errorf("%w: schedule_wday uses bits outside 0..6", ErrInvalidInput)
		}
		input.ScheduleMday = nil
	case taskdomain.RepeatableMonthly:
		if input.Deadline == nil {
			return CreateInput{}, fmt.Errorf("%w: deadline is required for monthly tasks (start date + base time)", ErrInvalidInput)
		}
		if input.ScheduleMday == nil {
			return CreateInput{}, fmt.Errorf("%w: schedule_mday is required for monthly tasks", ErrInvalidInput)
		}
		if !taskdomain.ValidateMday(*input.ScheduleMday) {
			return CreateInput{}, fmt.Errorf("%w: schedule_mday uses bits outside 0..30", ErrInvalidInput)
		}
		input.ScheduleWday = nil
	case taskdomain.RepeatableDaily:
		if input.Deadline == nil {
			return CreateInput{}, fmt.Errorf("%w: deadline is required for daily tasks (start date + base time)", ErrInvalidInput)
		}
		if input.ScheduleMday != nil && !taskdomain.ValidateMday(*input.ScheduleMday) {
			return CreateInput{}, fmt.Errorf("%w: schedule_mday uses bits outside 0..30", ErrInvalidInput)
		}
		input.ScheduleWday = nil
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}
	if input.Repeatable == "" {
		input.Repeatable = taskdomain.RepeatableNone
	}
	if !input.Repeatable.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid repeatable value", ErrInvalidInput)
	}

	switch input.Repeatable {
	case taskdomain.RepeatableNone:
		input.ScheduleWday = nil
		input.ScheduleMday = nil
	case taskdomain.RepeatableWeekly:
		if input.ScheduleWday == nil {
			return UpdateInput{}, fmt.Errorf("%w: schedule_wday is required for weekly tasks", ErrInvalidInput)
		}
		if !taskdomain.ValidateWday(*input.ScheduleWday) {
			return UpdateInput{}, fmt.Errorf("%w: schedule_wday uses bits outside 0..6", ErrInvalidInput)
		}
		input.ScheduleMday = nil
	case taskdomain.RepeatableMonthly:
		if input.ScheduleMday == nil {
			return UpdateInput{}, fmt.Errorf("%w: schedule_mday is required for monthly tasks", ErrInvalidInput)
		}
		if !taskdomain.ValidateMday(*input.ScheduleMday) {
			return UpdateInput{}, fmt.Errorf("%w: schedule_mday uses bits outside 0..30", ErrInvalidInput)
		}
		input.ScheduleWday = nil
	case taskdomain.RepeatableDaily:
		if input.ScheduleMday != nil && !taskdomain.ValidateMday(*input.ScheduleMday) {
			return UpdateInput{}, fmt.Errorf("%w: schedule_mday uses bits outside 0..30", ErrInvalidInput)
		}
		input.ScheduleWday = nil
	}

	return input, nil
}
