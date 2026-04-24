package transporthttp

import (
	"net/http"

	"github.com/gorilla/mux"

	swaggerdocs "example.com/taskservice/internal/transport/http/docs"
	httphandlers "example.com/taskservice/internal/transport/http/handlers"
)

func NewRouter(taskHandler *httphandlers.TaskHandler, taskTemplateHandler *httphandlers.TaskTemplateHandler, docsHandler *swaggerdocs.Handler) *mux.Router {
	router := mux.NewRouter().StrictSlash(true)

	router.HandleFunc("/swagger/openapi.json", docsHandler.ServeSpec).Methods(http.MethodGet)
	router.HandleFunc("/swagger/", docsHandler.ServeUI).Methods(http.MethodGet)
	router.HandleFunc("/swagger", docsHandler.RedirectToUI).Methods(http.MethodGet)

	api := router.PathPrefix("/api/v1").Subrouter()

	api.HandleFunc("/tasks", taskHandler.Create).Methods(http.MethodPost)
	api.HandleFunc("/tasks", taskHandler.List).Methods(http.MethodGet)
	api.HandleFunc("/tasks/{id:[0-9]+}", taskHandler.GetByID).Methods(http.MethodGet)
	api.HandleFunc("/tasks/{id:[0-9]+}", taskHandler.Update).Methods(http.MethodPut)
	api.HandleFunc("/tasks/{id:[0-9]+}", taskHandler.Delete).Methods(http.MethodDelete)
	api.HandleFunc("/task-templates/preview", taskTemplateHandler.Preview).Methods(http.MethodPost)
	api.HandleFunc("/task-templates", taskTemplateHandler.Create).Methods(http.MethodPost)
	api.HandleFunc("/task-templates", taskTemplateHandler.List).Methods(http.MethodGet)
	api.HandleFunc("/task-templates/{id:[0-9]+}", taskTemplateHandler.GetByID).Methods(http.MethodGet)
	api.HandleFunc("/task-templates/{id:[0-9]+}/history", taskTemplateHandler.History).Methods(http.MethodGet)
	api.HandleFunc("/task-templates/{id:[0-9]+}/pause", taskTemplateHandler.Pause).Methods(http.MethodPost)
	api.HandleFunc("/task-templates/{id:[0-9]+}/resume", taskTemplateHandler.Resume).Methods(http.MethodPost)
	api.HandleFunc("/task-templates/{id:[0-9]+}/archive", taskTemplateHandler.Archive).Methods(http.MethodPost)
	api.HandleFunc("/task-templates/{id:[0-9]+}/activate", taskTemplateHandler.Activate).Methods(http.MethodPost)
	api.HandleFunc("/task-templates/{id:[0-9]+}", taskTemplateHandler.Update).Methods(http.MethodPut)
	api.HandleFunc("/task-templates/{id:[0-9]+}", taskTemplateHandler.Delete).Methods(http.MethodDelete)

	return router
}
