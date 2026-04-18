package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

const selectCols = `id, parent_id, title, description, status, schedule_wday, schedule_mday, deadline, repeatable, created_at, updated_at`

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	query := `
		INSERT INTO tasks (parent_id, title, description, status, schedule_wday, schedule_mday, deadline, repeatable, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING ` + selectCols

	row := r.pool.QueryRow(ctx, query,
		task.ParentID, task.Title, task.Description, string(task.Status),
		task.ScheduleWday, task.ScheduleMday, task.Deadline,
		string(task.Repeatable), task.CreatedAt, task.UpdatedAt,
	)
	return scanTask(row)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	query := `SELECT ` + selectCols + ` FROM tasks WHERE id = $1`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	query := `
		UPDATE tasks
		SET title=$1, description=$2, status=$3, schedule_wday=$4, schedule_mday=$5,
		    deadline=$6, repeatable=$7, updated_at=$8
		WHERE id=$9
		RETURNING ` + selectCols

	row := r.pool.QueryRow(ctx, query,
		task.Title, task.Description, string(task.Status),
		task.ScheduleWday, task.ScheduleMday, task.Deadline,
		string(task.Repeatable), task.UpdatedAt, task.ID,
	)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}
	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	query := `SELECT ` + selectCols + ` FROM tasks ORDER BY id DESC`
	return queryTasks(ctx, r.pool, query)
}

// ListForPeriod возвращает все задачи, у которых deadline::date попадает в [from,to]:
// разовые задачи, repeatable-шаблоны как реальные задачи и материализованные экземпляры.
func (r *Repository) ListForPeriod(ctx context.Context, from, to time.Time) ([]taskdomain.Task, error) {
	query := `
		SELECT ` + selectCols + ` FROM tasks
		WHERE deadline::date BETWEEN $1::date AND $2::date
		ORDER BY deadline ASC NULLS LAST, id ASC`
	return queryTasks(ctx, r.pool, query, from, to)
}

// ListTemplates возвращает все шаблоны повторяющихся задач.
func (r *Repository) ListTemplates(ctx context.Context) ([]taskdomain.Task, error) {
	query := `SELECT ` + selectCols + ` FROM tasks WHERE repeatable != 'none' AND parent_id IS NULL`
	return queryTasks(ctx, r.pool, query)
}

// UpsertOccurrence создает или обновляет материализованный экземпляр repeatable-шаблона.
// Уникальность определяется по parent_id + occurrence_date (UTC-дата deadline).
func (r *Repository) UpsertOccurrence(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	if task.Deadline == nil {
		return nil, errors.New("deadline is required for occurrence")
	}
	// occurrence_date — стабильная UTC-дата, вычисленная в Go, без зависимости от session timezone.
	occDate := task.Deadline.UTC().Truncate(24 * time.Hour)

	var existingID int64
	err := r.pool.QueryRow(ctx,
		`SELECT id FROM tasks WHERE parent_id = $1 AND occurrence_date = $2`,
		task.ParentID, occDate,
	).Scan(&existingID)

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	if err == nil {
		// Обновляем существующий экземпляр.
		query := `
			UPDATE tasks
			SET title=$1, description=$2, status=$3, deadline=$4, updated_at=NOW()
			WHERE id=$5
			RETURNING ` + selectCols
		row := r.pool.QueryRow(ctx, query,
			task.Title, task.Description, string(task.Status), task.Deadline, existingID,
		)
		return scanTask(row)
	}

	// Создаем новый экземпляр; occurrence_date хранится явно для стабильного unique-индекса.
	query := `
		INSERT INTO tasks (parent_id, title, description, status, deadline, occurrence_date, repeatable, schedule_wday, schedule_mday, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, 'none', NULL, NULL, NOW(), NOW())
		RETURNING ` + selectCols
	row := r.pool.QueryRow(ctx, query,
		task.ParentID, task.Title, task.Description, string(task.Status), task.Deadline, occDate,
	)
	return scanTask(row)
}

func queryTasks(ctx context.Context, pool *pgxpool.Pool, query string, args ...any) ([]taskdomain.Task, error) {
	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *task)
	}
	return tasks, rows.Err()
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task       taskdomain.Task
		status     string
		repeatable string
	)
	if err := scanner.Scan(
		&task.ID,
		&task.ParentID,
		&task.Title,
		&task.Description,
		&status,
		&task.ScheduleWday,
		&task.ScheduleMday,
		&task.Deadline,
		&repeatable,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}
	task.Status = taskdomain.Status(status)
	task.Repeatable = taskdomain.Repeatable(repeatable)
	return &task, nil
}
