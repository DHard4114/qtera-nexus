package auth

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

// Register godoc
// @Summary      Registrasi user baru
// @Description  Membuat akun baru dengan name, email, dan password
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request body RegisterRequest true "Data registrasi"
// @Success      201 {object} response.Envelope{data=AuthResponse}
// @Failure      400 {object} response.Envelope "Validation error"
// @Failure      409 {object} response.Envelope "Email already registered"
// @Router       /auth/register [post]
func (h *Handler) Register(c *gin.Context) {
	var input RegisterRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "name, valid email, and password min 8 chars are required")
		return
	}
	output, err := h.service.Register(c.Request.Context(), input)
	if err != nil {
		response.Error(c, http.StatusConflict, "email already registered")
		return
	}
	response.Created(c, output)
}

// Login godoc
// @Summary      Login user
// @Description  Autentikasi user dan mengembalikan JWT token
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request body LoginRequest true "Kredensial login"
// @Success      200 {object} response.Envelope{data=AuthResponse}
// @Failure      400 {object} response.Envelope "Validation error"
// @Failure      401 {object} response.Envelope "Invalid email or password"
// @Router       /auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var input LoginRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "valid email and password are required")
		return
	}
	output, err := h.service.Login(c.Request.Context(), input)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid credentials")
		return
	}
	response.OK(c, output)
}

// Me godoc
// @Summary      Profil user saat ini
// @Description  Mengambil data user berdasarkan token JWT
// @Tags         Authentication
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} response.Envelope{data=internal_models.User}
// @Failure      401 {object} response.Envelope "Unauthorized"
// @Router       /auth/me [get]
func (h *Handler) Me(c *gin.Context) {
	u, err := h.service.Me(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		response.Error(c, http.StatusNotFound, "user not found")
		return
	}
	response.OK(c, u)
}

// UpdateProfile godoc
// @Summary      Update profil user
// @Description  Mengubah nama, job title, dan bio
// @Tags         Authentication
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body ProfileRequest true "Data profil baru"
// @Success      200 {object} response.Envelope{data=internal_models.User}
// @Failure      400 {object} response.Envelope "Validation error"
// @Failure      401 {object} response.Envelope "Unauthorized"
// @Router       /auth/profile [put]
func (h *Handler) UpdateProfile(c *gin.Context) {
	var input ProfileRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "name is required")
		return
	}
	u, err := h.service.UpdateProfile(c.Request.Context(), middleware.UserID(c), input)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to update profile")
		return
	}
	response.OK(c, u)
}

// ChangePassword godoc
// @Summary      Ganti password
// @Description  Mengganti password user yang sedang login
// @Tags         Authentication
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body ChangePasswordRequest true "Password lama dan baru"
// @Success      200 {object} response.Envelope{data=map[string]string}
// @Failure      400 {object} response.Envelope "Validation error or wrong password"
// @Failure      401 {object} response.Envelope "Unauthorized"
// @Router       /auth/change-password [post]
func (h *Handler) ChangePassword(c *gin.Context) {
	var input ChangePasswordRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "current password and new password min 8 chars are required")
		return
	}
	err := h.service.ChangePassword(c.Request.Context(), middleware.UserID(c), input)
	if errors.Is(err, ErrInvalidCredentials) {
		response.Error(c, http.StatusUnauthorized, "current password is incorrect")
		return
	}
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to change password")
		return
	}
	response.OK(c, true)
}
