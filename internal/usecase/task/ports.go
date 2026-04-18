package task

import (
	"context"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
	ListForPeriod(ctx context.Context, from, to time.Time) ([]taskdomain.Task, error)
	ListTemplates(ctx context.Context) ([]taskdomain.Task, error)
	UpsertOccurrence(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
	ListForPeriod(ctx context.Context, from, to time.Time) ([]taskdomain.TaskListItem, error)
}

type CreateInput struct {
	ParentID     *int64
	Title        string
	Description  string
	Status       taskdomain.Status
	ScheduleWday *int32
	ScheduleMday *int32
	Deadline     *time.Time
	Repeatable   taskdomain.Repeatable
}

type UpdateInput struct {
	Title        string
	Description  string
	Status       taskdomain.Status
	ScheduleWday *int32
	ScheduleMday *int32
	Deadline     *time.Time
	Repeatable   taskdomain.Repeatable
}

