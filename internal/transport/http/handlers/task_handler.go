package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

type TaskHandler struct {
	usecase taskusecase.Usecase
}

func NewTaskHandler(usecase taskusecase.Usecase) *TaskHandler {
	return &TaskHandler{usecase: usecase}
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequestDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	created, err := h.usecase.Create(r.Context(), taskusecase.CreateInput{
		ParentID:     req.ParentID,
		Title:        req.Title,
		Description:  req.Description,
		Status:       req.Status,
		ScheduleWday: daysToMask(req.ScheduleWday),
		ScheduleMday: daysToMask(req.ScheduleMday),
		Deadline:     req.Deadline,
		Repeatable:   req.Repeatable,
	})
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newPublicTaskDTO(created))
}

func (h *TaskHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	task, err := h.usecase.GetByID(r.Context(), id)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	if r.URL.Query().Get("details") == "true" {
		writeJSON(w, http.StatusOK, newDetailedTaskDTO(task))
		return
	}
	writeJSON(w, http.StatusOK, newPublicTaskDTO(task))
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req taskMutationDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	updated, err := h.usecase.Update(r.Context(), id, taskusecase.UpdateInput{
		Title:        req.Title,
		Description:  req.Description,
		Status:       req.Status,
		ScheduleWday: daysToMask(req.ScheduleWday),
		ScheduleMday: daysToMask(req.ScheduleMday),
		Deadline:     req.Deadline,
		Repeatable:   req.Repeatable,
	})
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newPublicTaskDTO(updated))
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := h.usecase.Delete(r.Context(), id); err != nil {
		writeUsecaseError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// List возвращает старый DTO без from/to, detailed DTO для UI с details=true,
// расширенный schedule DTO с from/to.
func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	if fromStr != "" || toStr != "" {
		if fromStr == "" || toStr == "" {
			writeError(w, http.StatusBadRequest, errors.New("both 'from' and 'to' query params are required"))
			return
		}
		from, err := time.Parse("2006-01-02", fromStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, errors.New("invalid 'from' date, expected YYYY-MM-DD"))
			return
		}
		to, err := time.Parse("2006-01-02", toStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, errors.New("invalid 'to' date, expected YYYY-MM-DD"))
			return
		}
		items, err := h.usecase.ListForPeriod(r.Context(), from, to)
		if err != nil {
			writeUsecaseError(w, err)
			return
		}
		response := make([]taskListItemDTO, 0, len(items))
		for i := range items {
			response = append(response, newTaskListItemDTO(&items[i]))
		}
		writeJSON(w, http.StatusOK, response)
		return
	}

	tasks, err := h.usecase.List(r.Context())
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	if r.URL.Query().Get("details") == "true" {
		response := make([]detailedTaskDTO, 0, len(tasks))
		for i := range tasks {
			response = append(response, newDetailedTaskDTO(&tasks[i]))
		}
		writeJSON(w, http.StatusOK, response)
		return
	}

	response := make([]publicTaskDTO, 0, len(tasks))
	for i := range tasks {
		response = append(response, newPublicTaskDTO(&tasks[i]))
	}
	writeJSON(w, http.StatusOK, response)
}

func getIDFromRequest(r *http.Request) (int64, error) {
	rawID := mux.Vars(r)["id"]
	if rawID == "" {
		return 0, errors.New("missing task id")
	}
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid task id")
	}
	return id, nil
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func writeUsecaseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, taskdomain.ErrNotFound):
		writeError(w, http.StatusNotFound, err)
	case errors.Is(err, taskusecase.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err)
	default:
		writeError(w, http.StatusInternalServerError, err)
	}
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
