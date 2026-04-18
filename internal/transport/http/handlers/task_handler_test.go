package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"

	taskdomain "example.com/taskservice/internal/domain/task"
	handlers "example.com/taskservice/internal/transport/http/handlers"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

// stubUsecase — минимальная заглушка Usecase для handler-тестов.
type stubUsecase struct {
	tasks   []taskdomain.Task
	items   []taskdomain.TaskListItem
	created *taskdomain.Task
	nextID  int64
}

func (s *stubUsecase) Create(_ context.Context, input taskusecase.CreateInput) (*taskdomain.Task, error) {
	s.nextID++
	now := time.Now().UTC()
	t := &taskdomain.Task{
		ID:          s.nextID,
		ParentID:    input.ParentID,
		Title:       input.Title,
		Description: input.Description,
		Status:      input.Status,
		Deadline:    input.Deadline,
		Repeatable:  input.Repeatable,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.created = t
	return t, nil
}

func (s *stubUsecase) GetByID(_ context.Context, id int64) (*taskdomain.Task, error) {
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			return &s.tasks[i], nil
		}
	}
	return nil, taskdomain.ErrNotFound
}

func (s *stubUsecase) Update(_ context.Context, id int64, input taskusecase.UpdateInput) (*taskdomain.Task, error) {
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Title = input.Title
			s.tasks[i].Status = input.Status
			return &s.tasks[i], nil
		}
	}
	return nil, taskdomain.ErrNotFound
}

func (s *stubUsecase) Delete(_ context.Context, _ int64) error { return nil }

func (s *stubUsecase) List(_ context.Context) ([]taskdomain.Task, error) {
	return s.tasks, nil
}

func (s *stubUsecase) ListForPeriod(_ context.Context, _, _ time.Time) ([]taskdomain.TaskListItem, error) {
	return s.items, nil
}

func newRouter(svc taskusecase.Usecase) *mux.Router {
	h := handlers.NewTaskHandler(svc)
	r := mux.NewRouter()
	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/tasks", h.Create).Methods(http.MethodPost)
	api.HandleFunc("/tasks", h.List).Methods(http.MethodGet)
	api.HandleFunc("/tasks/{id:[0-9]+}", h.GetByID).Methods(http.MethodGet)
	api.HandleFunc("/tasks/{id:[0-9]+}", h.Update).Methods(http.MethodPut)
	api.HandleFunc("/tasks/{id:[0-9]+}", h.Delete).Methods(http.MethodDelete)
	return r
}

// TestList_OldDTOWithoutPeriod проверяет, что GET /tasks без параметров возвращает старый DTO.
func TestList_OldDTOWithoutPeriod(t *testing.T) {
	now := time.Now().UTC()
	svc := &stubUsecase{tasks: []taskdomain.Task{
		{ID: 1, Title: "Task A", Description: "Desc", Status: taskdomain.StatusNew, CreatedAt: now, UpdatedAt: now},
	}}
	r := newRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var resp []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp) != 1 {
		t.Fatalf("expected 1 item, got %d", len(resp))
	}

	item := resp[0]
	// Должны присутствовать старые поля.
	for _, key := range []string{"id", "title", "description", "status", "created_at", "updated_at"} {
		if _, ok := item[key]; !ok {
			t.Errorf("expected field %q in response", key)
		}
	}
	// Новые поля schedule/repeatable не должны присутствовать в старом DTO.
	for _, key := range []string{"parent_id", "repeatable", "schedule_wday", "schedule_mday", "deadline", "virtual"} {
		if _, ok := item[key]; ok {
			t.Errorf("unexpected field %q in old list DTO", key)
		}
	}
}

// TestList_DetailedDTOForUI проверяет, что UI может получить созданные задачи с расписанием.
func TestList_DetailedDTOForUI(t *testing.T) {
	now := time.Now().UTC()
	deadline := time.Date(2026, 4, 18, 10, 0, 0, 0, time.UTC)
	wday := int32(0b0001010) // Вт + Чт
	svc := &stubUsecase{tasks: []taskdomain.Task{
		{
			ID:           1,
			Title:        "CRM follow-up",
			Description:  "Call customer",
			Status:       taskdomain.StatusInProgress,
			Repeatable:   taskdomain.RepeatableWeekly,
			ScheduleWday: &wday,
			Deadline:     &deadline,
			CreatedAt:    now,
			UpdatedAt:    now,
		},
	}}
	r := newRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks?details=true", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var resp []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp) != 1 {
		t.Fatalf("expected 1 item, got %d", len(resp))
	}

	item := resp[0]
	if item["repeatable"] != "weekly" {
		t.Errorf("expected repeatable=weekly, got %v", item["repeatable"])
	}
	if item["deadline"] == nil {
		t.Error("expected deadline in detailed DTO")
	}
	days, ok := item["schedule_wday"].([]any)
	if !ok {
		t.Fatalf("expected schedule_wday array, got %T", item["schedule_wday"])
	}
	if len(days) != 2 || days[0].(float64) != 2 || days[1].(float64) != 4 {
		t.Errorf("expected schedule_wday [2,4], got %v", days)
	}
}

// TestList_ScheduleDTOWithPeriod проверяет, что GET /tasks?from=&to= возвращает schedule DTO.
func TestList_ScheduleDTOWithPeriod(t *testing.T) {
	deadline := time.Date(2026, 4, 21, 10, 0, 0, 0, time.UTC)
	parentID := int64(42)
	svc := &stubUsecase{items: []taskdomain.TaskListItem{
		{
			ID:           nil,
			ParentID:     &parentID,
			SourceTaskID: 42,
			Virtual:      true,
			Title:        "Weekly report",
			Status:       taskdomain.StatusNew,
			Deadline:     &deadline,
			Repeatable:   taskdomain.RepeatableWeekly,
		},
	}}
	r := newRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks?from=2026-04-18&to=2026-04-30", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var resp []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp) != 1 {
		t.Fatalf("expected 1 item, got %d", len(resp))
	}

	item := resp[0]
	if item["virtual"] != true {
		t.Errorf("expected virtual=true in schedule DTO")
	}
	if _, ok := item["parent_id"]; !ok {
		t.Errorf("expected parent_id in schedule DTO")
	}
}

// TestCreate_OldBodyNoDeadline проверяет обратную совместимость: старый body без deadline работает.
func TestCreate_OldBodyNoDeadline(t *testing.T) {
	svc := &stubUsecase{}
	r := newRouter(svc)

	body := `{"title":"Prepare release","description":"Collect release notes","status":"new"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	// Response должен быть старым publicTaskDTO.
	for _, key := range []string{"id", "title", "description", "status", "created_at", "updated_at"} {
		if _, ok := resp[key]; !ok {
			t.Errorf("expected field %q in response", key)
		}
	}
	for _, key := range []string{"parent_id", "repeatable", "schedule_wday", "deadline", "virtual"} {
		if _, ok := resp[key]; ok {
			t.Errorf("unexpected field %q in create response", key)
		}
	}
}

// TestCreate_WithParentID проверяет, что POST /tasks с parent_id создаёт materialized occurrence.
func TestCreate_WithParentID(t *testing.T) {
	svc := &stubUsecase{}
	r := newRouter(svc)

	body := `{"parent_id":42,"title":"Changed title","status":"done","deadline":"2026-04-21T10:00:00Z"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if svc.created == nil {
		t.Fatal("expected usecase.Create to be called")
	}
	if svc.created.ParentID == nil || *svc.created.ParentID != 42 {
		t.Errorf("expected parent_id=42, got %v", svc.created.ParentID)
	}
}

// TestOccurrencesRouteNotRegistered проверяет, что /tasks/{id}/occurrences возвращает 404/405.
func TestOccurrencesRouteNotRegistered(t *testing.T) {
	svc := &stubUsecase{}
	r := newRouter(svc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks/1/occurrences", bytes.NewBufferString("{}"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code == http.StatusOK || rec.Code == http.StatusCreated {
		t.Errorf("occurrences route should not be registered, got %d", rec.Code)
	}
}
