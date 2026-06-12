package projects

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
// @Summary      Daftar proyek
// @Description  Mendapatkan daftar proyek dengan filter dan pagination
// @Tags         Projects
// @Security     BearerAuth
// @Produce      json
// @Param        page      query int false "Nomor halaman" default(1)
// @Param        limit     query int false "Jumlah per halaman" default(20)
// @Param        sort_by   query string false "Urutkan (created_at, title, status)" default(created_at)
// @Param        sort_dir  query string false "asc/desc" default(desc)
// @Param        search    query string false "Cari berdasarkan judul"
// @Param        status    query string false "Filter status (planning, active, paused, done)"
// @Success      200 {object} response.Envelope{data=[]internal_models.Project,meta=response.Meta}
// @Failure      401 {object} response.Envelope
// @Router       /projects [get]
func (h *Handler) List(c *gin.Context) {
	page := pagination.FromQuery(c, map[string]string{
		"created_at": "created_at",
		"updated_at": "updated_at",
		"name":       "name",
		"status":     "status",
		"due_date":   "due_date",
	}, "updated_at")

	items, total, err := h.service.List(c.Request.Context(), page, c.Query("status"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to load projects")
		return
	}

	response.OKWithMeta(c, items, response.Meta{
		Page:       page.Page,
		Limit:      page.Limit,
		Total:      total,
		TotalPages: (int(total) + page.Limit - 1) / page.Limit,
	})
}

// Create godoc
// @Summary      Buat proyek baru
// @Tags         Projects
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body CreateProjectRequest true "Data proyek baru"
// @Success      201 {object} response.Envelope{data=internal_models.Project}
// @Failure      400 {object} response.Envelope "Validation error"
// @Failure      401 {object} response.Envelope
// @Router       /projects [post]
func (h *Handler) Create(c *gin.Context) {
	var input CreateProjectRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "project name is required")
		return
	}
	item, err := h.service.Create(c.Request.Context(), input, middleware.UserID(c))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to create project")
		return
	}
	response.Created(c, item)
}

// Get godoc
// @Summary      Detail proyek
// @Tags         Projects
// @Security     BearerAuth
// @Produce      json
// @Param        id path string true "Project ID (UUID)"
// @Success      200 {object} response.Envelope{data=internal_models.Project}
// @Failure      401 {object} response.Envelope
// @Failure      404 {object} response.Envelope "Project not found"
// @Router       /projects/{id} [get]
func (h *Handler) Get(c *gin.Context) {
	item, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "project not found")
		return
	}
	response.OK(c, item)
}

// Update godoc
// @Summary      Update proyek
// @Tags         Projects
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id path string true "Project ID"
// @Param        request body UpdateProjectRequest true "Data yang akan diupdate"
// @Success      200 {object} response.Envelope{data=internal_models.Project}
// @Failure      400 {object} response.Envelope "Validation error"
// @Failure      401 {object} response.Envelope
// @Failure      403 {object} response.Envelope "Forbidden (bukan owner)"
// @Failure      404 {object} response.Envelope "Project not found"
// @Router       /projects/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	var input UpdateProjectRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "project name is required")
		return
	}
	item, err := h.service.Update(c.Request.Context(), c.Param("id"), input, middleware.UserID(c), middleware.Role(c))
	if errors.Is(err, ErrForbidden) {
		response.Error(c, http.StatusForbidden, "only owner or admin can update this project")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to update project")
		return
	}
	response.OK(c, item)
}

// Delete godoc
// @Summary      Hapus proyek (soft delete)
// @Tags         Projects
// @Security     BearerAuth
// @Produce      json
// @Param        id path string true "Project ID"
// @Success      204 "No Content"
// @Failure      401 {object} response.Envelope
// @Failure      403 {object} response.Envelope
// @Failure      404 {object} response.Envelope
// @Router       /projects/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	err := h.service.Delete(c.Request.Context(), c.Param("id"), middleware.UserID(c), middleware.Role(c))
	if errors.Is(err, ErrForbidden) {
		response.Error(c, http.StatusForbidden, "only owner or admin can delete this project")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to delete project")
		return
	}
	response.OK(c, true)
}
