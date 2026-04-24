package handlers

import (
	"errors"
	"net/http"
	"strconv"

	tasktemplatedomain "example.com/taskservice/internal/domain/tasktemplate"
	tasktemplateusecase "example.com/taskservice/internal/usecase/tasktemplate"
)

type TaskTemplateHandler struct {
	usecase tasktemplateusecase.Usecase
}

func NewTaskTemplateHandler(usecase tasktemplateusecase.Usecase) *TaskTemplateHandler {
	return &TaskTemplateHandler{usecase: usecase}
}

func (h *TaskTemplateHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req taskTemplateMutationDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input, err := req.toCreateInput()
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	created, err := h.usecase.Create(r.Context(), input)
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, newTaskTemplateDTO(created))
}

func (h *TaskTemplateHandler) Preview(w http.ResponseWriter, r *http.Request) {
	var req taskTemplateMutationDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input, err := req.toCreateInput()
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	preview, err := h.usecase.Preview(r.Context(), input)
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newPreviewTaskTemplateDTO(preview))
}

func (h *TaskTemplateHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	template, err := h.usecase.GetByID(r.Context(), id)
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newTaskTemplateDTO(template))
}

func (h *TaskTemplateHandler) History(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	output, err := h.usecase.History(r.Context(), id)
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newTaskTemplateHistoryDTO(output))
}

func (h *TaskTemplateHandler) Resume(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req versionedActionDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	template, err := h.usecase.Resume(r.Context(), id, req.Version)
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newTaskTemplateDTO(template))
}

func (h *TaskTemplateHandler) Pause(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req pauseTaskTemplateDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input, err := req.toPauseInput()
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	template, err := h.usecase.Pause(r.Context(), id, input)
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newTaskTemplateDTO(template))
}

func (h *TaskTemplateHandler) Archive(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req versionedActionDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	template, err := h.usecase.Archive(r.Context(), id, req.Version)
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newTaskTemplateDTO(template))
}

func (h *TaskTemplateHandler) Activate(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req versionedActionDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	template, err := h.usecase.Activate(r.Context(), id, req.Version)
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newTaskTemplateDTO(template))
}

func (h *TaskTemplateHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req taskTemplateMutationDTO
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	input, err := req.toUpdateInput()
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	updated, err := h.usecase.Update(r.Context(), id, input)
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newTaskTemplateDTO(updated))
}

func (h *TaskTemplateHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	version, err := parseVersionQuery(r, "version")
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := h.usecase.Delete(r.Context(), id, version); err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TaskTemplateHandler) List(w http.ResponseWriter, r *http.Request) {
	filter, err := taskTemplateListFilterFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	result, err := h.usecase.List(r.Context(), filter)
	if err != nil {
		writeTemplateUsecaseError(w, err)
		return
	}

	response := make([]taskTemplateDTO, 0, len(result.Items))
	for i := range result.Items {
		response = append(response, newTaskTemplateDTO(&result.Items[i]))
	}

	writeJSON(w, http.StatusOK, pagedTaskTemplatesDTO{Items: response, Total: result.Total})
}

func writeTemplateUsecaseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, tasktemplatedomain.ErrNotFound):
		writeError(w, http.StatusNotFound, err)
	case errors.Is(err, tasktemplateusecase.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err)
	case errors.Is(err, tasktemplateusecase.ErrConflict):
		writeError(w, http.StatusConflict, err)
	default:
		writeError(w, http.StatusInternalServerError, err)
	}
}

func taskTemplateListFilterFromRequest(r *http.Request) (tasktemplateusecase.ListFilter, error) {
	query := r.URL.Query()
	filter := tasktemplateusecase.ListFilter{}

	if limit := query.Get("limit"); limit != "" {
		value, err := strconv.Atoi(limit)
		if err != nil {
			return tasktemplateusecase.ListFilter{}, errors.New("invalid limit")
		}
		filter.Limit = value
	}
	if offset := query.Get("offset"); offset != "" {
		value, err := strconv.Atoi(offset)
		if err != nil {
			return tasktemplateusecase.ListFilter{}, errors.New("invalid offset")
		}
		filter.Offset = value
	}
	if recurrence := query.Get("recurrence"); recurrence != "" {
		value := tasktemplatedomain.RecurrenceType(recurrence)
		filter.Recurrence = &value
	}
	if paused := query.Get("is_paused"); paused != "" {
		value, err := strconv.ParseBool(paused)
		if err != nil {
			return tasktemplateusecase.ListFilter{}, errors.New("invalid is_paused")
		}
		filter.IsPaused = &value
	}
	if completed := query.Get("completed"); completed != "" {
		value, err := strconv.ParseBool(completed)
		if err != nil {
			return tasktemplateusecase.ListFilter{}, errors.New("invalid completed")
		}
		filter.Completed = &value
	}
	if inactive := query.Get("is_inactive"); inactive != "" {
		value, err := strconv.ParseBool(inactive)
		if err != nil {
			return tasktemplateusecase.ListFilter{}, errors.New("invalid is_inactive")
		}
		filter.IsInactive = &value
	}
	if includeInactive := query.Get("include_inactive"); includeInactive != "" {
		value, err := strconv.ParseBool(includeInactive)
		if err != nil {
			return tasktemplateusecase.ListFilter{}, errors.New("invalid include_inactive")
		}
		filter.IncludeInactive = value
	}
	filter.SortBy = query.Get("sort_by")
	filter.SortOrder = query.Get("sort_order")

	return filter, nil
}

func parseVersionQuery(r *http.Request, key string) (int64, error) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return 0, errors.New("missing version")
	}

	version, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || version <= 0 {
		return 0, errors.New("invalid version")
	}

	return version, nil
}
