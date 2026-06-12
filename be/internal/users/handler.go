package users

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"qtera-taskflow/be/pkg/middleware"
	"qtera-taskflow/be/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// List godoc
// @Summary      Daftar semua user (hanya admin)
// @Description  Mendapatkan daftar user dengan pagination dan pencarian
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Param        page   query int false "Page" default(1)
// @Param        limit  query int false "Limit" default(20)
// @Param        search query string false "Cari berdasarkan nama atau email"
// @Success      200 {object} response.Envelope{data=[]UserResponse,meta=response.Meta}
// @Failure      401 {object} response.Envelope
// @Failure      403 {object} response.Envelope "Forbidden (admin only)"
// @Router       /users [get]
func (h *Handler) List(c *gin.Context) {
	items, err := h.service.List(c.Request.Context(), middleware.Role(c))
	if errors.Is(err, ErrForbidden) {
		response.Error(c, http.StatusForbidden, "admin only")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to load users")
		return
	}
	response.OK(c, items)
}

// Get godoc
// @Summary      Detail user (hanya admin)
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Param        id path string true "User ID"
// @Success      200 {object} response.Envelope{data=UserResponse}
// @Failure      401 {object} response.Envelope
// @Failure      403 {object} response.Envelope "Forbidden"
// @Failure      404 {object} response.Envelope "User not found"
// @Router       /users/{id} [get]
func (h *Handler) Get(c *gin.Context) {
	item, err := h.service.Get(c.Request.Context(), c.Param("id"), middleware.Role(c))
	if errors.Is(err, ErrForbidden) {
		response.Error(c, http.StatusForbidden, "admin only")
		return
	}
	if err != nil {
		response.Error(c, http.StatusNotFound, "user not found")
		return
	}
	response.OK(c, item)
}
