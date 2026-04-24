package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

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
	var req taskMutationDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input := taskusecase.CreateInput{
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
	}
	if req.ScheduledFor != "" {
		scheduledFor, parseErr := parseDateField("scheduled_for", req.ScheduledFor)
		if parseErr != nil {
			writeError(w, http.StatusBadRequest, parseErr)
			return
		}
		input.ScheduledFor = &scheduledFor
	}

	created, err := h.usecase.Create(r.Context(), input)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, newTaskDTO(created))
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

	writeJSON(w, http.StatusOK, newTaskDTO(task))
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

	input := taskusecase.UpdateInput{
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
	}
	if req.ScheduledFor != "" {
		scheduledFor, parseErr := parseDateField("scheduled_for", req.ScheduledFor)
		if parseErr != nil {
			writeError(w, http.StatusBadRequest, parseErr)
			return
		}
		input.ScheduledFor = &scheduledFor
	}

	updated, err := h.usecase.Update(r.Context(), id, input)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newTaskDTO(updated))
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

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	input, err := taskListInputFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	result, err := h.usecase.List(r.Context(), input)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	response := make([]taskDTO, 0, len(result.Items))
	for i := range result.Items {
		response = append(response, newTaskDTO(&result.Items[i]))
	}

	writeJSON(w, http.StatusOK, pagedTasksDTO{Items: response, Total: result.Total})
}

func getIDFromRequest(r *http.Request) (int64, error) {
	rawID := mux.Vars(r)["id"]
	if rawID == "" {
		return 0, errors.New("missing task id")
	}

	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		return 0, errors.New("invalid task id")
	}

	if id <= 0 {
		return 0, errors.New("invalid task id")
	}

	return id, nil
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	return nil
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
	writeJSON(w, status, map[string]string{
		"error": err.Error(),
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(payload)
}

func taskListInputFromRequest(r *http.Request) (taskusecase.ListInput, error) {
	query := r.URL.Query()
	input := taskusecase.ListInput{}

	if limit := query.Get("limit"); limit != "" {
		value, err := strconv.Atoi(limit)
		if err != nil {
			return taskusecase.ListInput{}, errors.New("invalid limit")
		}
		input.Limit = value
	}
	if offset := query.Get("offset"); offset != "" {
		value, err := strconv.Atoi(offset)
		if err != nil {
			return taskusecase.ListInput{}, errors.New("invalid offset")
		}
		input.Offset = value
	}
	if rawStatus := query.Get("status"); rawStatus != "" {
		status := taskdomain.Status(rawStatus)
		input.Status = &status
	}
	if rawDateFrom := query.Get("date_from"); rawDateFrom != "" {
		date, err := parseDateField("date_from", rawDateFrom)
		if err != nil {
			return taskusecase.ListInput{}, err
		}
		input.DateFrom = &date
	}
	if rawDateTo := query.Get("date_to"); rawDateTo != "" {
		date, err := parseDateField("date_to", rawDateTo)
		if err != nil {
			return taskusecase.ListInput{}, err
		}
		input.DateTo = &date
	}
	if rawTemplateID := query.Get("source_template_id"); rawTemplateID != "" {
		value, err := strconv.ParseInt(rawTemplateID, 10, 64)
		if err != nil {
			return taskusecase.ListInput{}, errors.New("invalid source_template_id")
		}
		input.SourceTemplateID = &value
	}
	input.SortBy = query.Get("sort_by")
	input.SortOrder = query.Get("sort_order")

	return input, nil
}
