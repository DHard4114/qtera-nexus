package tasks

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"qtera-taskflow/be/pkg/middleware"
	"qtera-taskflow/be/pkg/pagination"
	"qtera-taskflow/be/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// List godoc
// @Summary      Daftar tugas
// @Description  Mendapatkan daftar tugas dengan berbagai filter dan pagination
// @Tags         Tasks
// @Security     BearerAuth
// @Produce      json
// @Param        page       query int false "Page" default(1)
// @Param        limit      query int false "Limit" default(20)
// @Param        sort_by    query string false "Sort by (created_at, due_date, priority, status)" default(created_at)
// @Param        sort_dir   query string false "asc/desc" default(desc)
// @Param        search     query string false "Cari judul"
// @Param        status     query string false "Filter status (todo, in_progress, review, done)"
// @Param        priority   query string false "Filter priority (low, medium, high)"
// @Param        project_id query string false "Filter berdasarkan project ID"
// @Success      200 {object} response.Envelope{data=[]internal_models.Task,meta=response.Meta}
// @Failure      401 {object} response.Envelope
// @Router       /tasks [get]
func (h *Handler) List(c *gin.Context) {
	page := pagination.FromQuery(c, map[string]string{
		"created_at": "t.created_at",
		"updated_at": "t.updated_at",
		"title":      "t.title",
		"status":     "t.status",
		"priority":   "t.priority",
		"due_date":   "t.due_date",
		"position":   "t.position",
	}, "created_at")
	items, total, err := h.service.List(c.Request.Context(), page, c.Query("status"), c.Query("priority"), c.Query("project_id"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to load tasks")
		return
	}
	response.OKWithMeta(c, items, response.Meta{
		Page:       page.Page,
		Limit:      page.Limit,
		Total:      total,
		TotalPages: (int(total) + page.Limit - 1) / page.Limit,
	})
}

// Summary godoc
// @Summary      Ringkasan jumlah tugas per status
// @Description  Mengembalikan hitungan tugas untuk status todo, in_progress, review, done, overdue
// @Tags         Tasks
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} response.Envelope{data=Summary}
// @Router       /tasks/summary [get]
func (h *Handler) Summary(c *gin.Context) {
	summary, err := h.service.Summary(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to load task summary")
		return
	}
	response.OK(c, summary)
}

// Create godoc
// @Summary      Buat tugas baru
// @Tags         Tasks
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body CreateTaskRequest true "Data tugas"
// @Success      201 {object} response.Envelope{data=internal_models.Task}
// @Failure      400 {object} response.Envelope "Validation error"
// @Router       /tasks [post]
func (h *Handler) Create(c *gin.Context) {
	var input CreateTaskRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "task title is required")
		return
	}
	item, err := h.service.Create(c.Request.Context(), input, middleware.UserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to create task")
		return
	}
	response.Created(c, item)
}

// Get godoc
// @Summary      Detail tugas
// @Tags         Tasks
// @Security     BearerAuth
// @Produce      json
// @Param        id path string true "Task ID"
// @Success      200 {object} response.Envelope{data=internal_models.Task}
// @Failure      404 {object} response.Envelope "Task not found"
// @Router       /tasks/{id} [get]
func (h *Handler) Get(c *gin.Context) {
	item, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "task not found")
		return
	}
	response.OK(c, item)
}

// Update godoc
// @Summary      Update tugas
// @Tags         Tasks
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id path string true "Task ID"
// @Param        request body UpdateTaskRequest true "Data update"
// @Success      200 {object} response.Envelope{data=internal_models.Task}
// @Failure      400 {object} response.Envelope "Validation error"
// @Failure      403 {object} response.Envelope "Forbidden (bukan creator/assignee)"
// @Failure      404 {object} response.Envelope "Task not found"
// @Router       /tasks/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	var input UpdateTaskRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "task title is required")
		return
	}
	item, err := h.service.Update(c.Request.Context(), c.Param("id"), input, middleware.UserID(c), middleware.Role(c))
	if errors.Is(err, ErrForbidden) {
		response.Error(c, http.StatusForbidden, "only creator, assignee, or admin can update this task")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to update task")
		return
	}
	response.OK(c, item)
}

// Delete godoc
// @Summary      Hapus tugas (soft delete)
// @Tags         Tasks
// @Security     BearerAuth
// @Produce      json
// @Param        id path string true "Task ID"
// @Success      204 "No Content"
// @Failure      403 {object} response.Envelope "Forbidden"
// @Failure      404 {object} response.Envelope "Task not found"
// @Router       /tasks/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	err := h.service.Delete(c.Request.Context(), c.Param("id"), middleware.UserID(c), middleware.Role(c))
	if errors.Is(err, ErrForbidden) {
		response.Error(c, http.StatusForbidden, "only creator, assignee, or admin can delete this task")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to delete task")
		return
	}
	response.NoContent(c)
}
