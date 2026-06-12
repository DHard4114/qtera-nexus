package analytics

import (
	"log"

	"net/http"

	"github.com/gin-gonic/gin"

	"qtera-taskflow/be/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Stats godoc
// @Summary      Statistik dashboard
// @Description  Mengembalikan data statistik untuk dashboard (total proyek, tugas, due today, overdue, completion rate, aktivitas terbaru)
// @Tags         Analytics
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} response.Envelope{data=DashboardStats}
// @Failure      401 {object} response.Envelope
// @Router       /analytics/stats [get]
func (h *Handler) Stats(c *gin.Context) {
	stats, err := h.service.Stats(c.Request.Context())

	if err != nil {
		log.Printf("ERROR ANALYTICS NYATA: %v", err)
		response.Error(c, http.StatusInternalServerError, "failed to load stats")
		return
	}
	response.OK(c, stats)
}
