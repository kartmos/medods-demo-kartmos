package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// createTaskRequestDTO принимает человекочитаемые номера дней:
//
//	schedule_wday: [1..7], где 1=Пн, 7=Вс
//	schedule_mday: [1..31]
//
// Backend конвертирует их в битовую маску через 1 << (day-1).
// parent_id: если передан — создаёт materialized occurrence повторяющейся задачи.
type createTaskRequestDTO struct {
	ParentID     *int64                `json:"parent_id"`
	Title        string                `json:"title"`
	Description  string                `json:"description"`
	Status       taskdomain.Status     `json:"status"`
	ScheduleWday []int32               `json:"schedule_wday"`
	ScheduleMday []int32               `json:"schedule_mday"`
	Deadline     *time.Time            `json:"deadline"`
	Repeatable   taskdomain.Repeatable `json:"repeatable"`
}

// taskMutationDTO используется для PUT /tasks/{id}.
type taskMutationDTO struct {
	Title        string                `json:"title"`
	Description  string                `json:"description"`
	Status       taskdomain.Status     `json:"status"`
	ScheduleWday []int32               `json:"schedule_wday"`
	ScheduleMday []int32               `json:"schedule_mday"`
	Deadline     *time.Time            `json:"deadline"`
	Repeatable   taskdomain.Repeatable `json:"repeatable"`
}

// publicTaskDTO — старый публичный DTO для одиночных операций и простого списка.
type publicTaskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// detailedTaskDTO используется UI для списка созданных задач с информацией о повторе.
type detailedTaskDTO struct {
	ID           int64                 `json:"id"`
	ParentID     *int64                `json:"parent_id"`
	Title        string                `json:"title"`
	Description  string                `json:"description"`
	Status       taskdomain.Status     `json:"status"`
	Deadline     *time.Time            `json:"deadline"`
	Repeatable   taskdomain.Repeatable `json:"repeatable"`
	ScheduleWday []int32               `json:"schedule_wday"`
	ScheduleMday []int32               `json:"schedule_mday"`
	CreatedAt    time.Time             `json:"created_at"`
	UpdatedAt    time.Time             `json:"updated_at"`
}

// taskListItemDTO — расширенный DTO только для GET /tasks?from=&to=.
type taskListItemDTO struct {
	ID           *int64                `json:"id"`
	ParentID     *int64                `json:"parent_id"`
	SourceTaskID int64                 `json:"source_task_id"`
	Virtual      bool                  `json:"virtual"`
	Title        string                `json:"title"`
	Description  string                `json:"description"`
	Status       taskdomain.Status     `json:"status"`
	Deadline     *time.Time            `json:"deadline"`
	Repeatable   taskdomain.Repeatable `json:"repeatable"`
	CreatedAt    *time.Time            `json:"created_at"`
	UpdatedAt    *time.Time            `json:"updated_at"`
}

// daysToMask конвертирует срез 1-based номеров дней в битовую маску.
// День d попадает в бит (d-1). Если срез пустой, возвращает nil.
func daysToMask(days []int32) *int32 {
	if len(days) == 0 {
		return nil
	}
	var mask int32
	for _, d := range days {
		if d >= 1 {
			mask |= 1 << (d - 1)
		}
	}
	return &mask
}

// wdayMaskToDays конвертирует маску дней недели в срез 1-based номеров дней [1..7].
func wdayMaskToDays(mask *int32) []int32 {
	if mask == nil {
		return nil
	}
	var days []int32
	for i := int32(0); i < 7; i++ {
		if (*mask>>i)&1 == 1 {
			days = append(days, i+1)
		}
	}
	return days
}

// mdayMaskToDays конвертирует маску дней месяца в срез 1-based номеров дней [1..31].
func mdayMaskToDays(mask *int32) []int32 {
	if mask == nil {
		return nil
	}
	var days []int32
	for i := int32(0); i < 31; i++ {
		if (*mask>>i)&1 == 1 {
			days = append(days, i+1)
		}
	}
	return days
}

func newPublicTaskDTO(task *taskdomain.Task) publicTaskDTO {
	return publicTaskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

func newDetailedTaskDTO(task *taskdomain.Task) detailedTaskDTO {
	return detailedTaskDTO{
		ID:           task.ID,
		ParentID:     task.ParentID,
		Title:        task.Title,
		Description:  task.Description,
		Status:       task.Status,
		Deadline:     task.Deadline,
		Repeatable:   task.Repeatable,
		ScheduleWday: wdayMaskToDays(task.ScheduleWday),
		ScheduleMday: mdayMaskToDays(task.ScheduleMday),
		CreatedAt:    task.CreatedAt,
		UpdatedAt:    task.UpdatedAt,
	}
}

func newTaskListItemDTO(item *taskdomain.TaskListItem) taskListItemDTO {
	return taskListItemDTO{
		ID:           item.ID,
		ParentID:     item.ParentID,
		SourceTaskID: item.SourceTaskID,
		Virtual:      item.Virtual,
		Title:        item.Title,
		Description:  item.Description,
		Status:       item.Status,
		Deadline:     item.Deadline,
		Repeatable:   item.Repeatable,
		CreatedAt:    item.CreatedAt,
		UpdatedAt:    item.UpdatedAt,
	}
}
