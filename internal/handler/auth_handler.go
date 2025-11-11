package handler

import (
    "encoding/json"
    "net/http"
    "pemrograman_fungsional/internal/jwt"
    "pemrograman_fungsional/internal/service"
	"pemrograman_fungsional/internal/model"
    "pemrograman_fungsional/pkg/response"
	
)

type AuthHandler struct {
    userService *service.UserService
    jwtService  *jwt.JWTService
}

func NewAuthHandler(us *service.UserService, js *jwt.JWTService) *AuthHandler {
    return &AuthHandler{userService: us, jwtService: js}
}

// Struktur request untuk login & register
type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

type RegisterRequest struct {
    Name     string `json:"name"`
    Email    string `json:"email"`
    Password string `json:"password"`
}

// POST /register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
    var req RegisterRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        response.Error(w, http.StatusBadRequest, "format JSON salah")
        return
    }

    user := model.User{
        Name:     req.Name,
        Email:    req.Email,
        Password: req.Password,
    }

    if err := h.userService.CreateUser(user); err != nil {
        response.Error(w, http.StatusBadRequest, err.Error())
        return
    }

    response.JSON(w, http.StatusCreated, map[string]string{
        "message": "Registrasi berhasil!",
    })
}


// POST /login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
    var req LoginRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        response.Error(w, http.StatusBadRequest, "format JSON salah")
        return
    }

    user, err := h.userService.ValidateCredentials(req.Email, req.Password)
    if err != nil {
        response.Error(w, http.StatusUnauthorized, err.Error())
        return
    }

    token, err := h.jwtService.GenerateToken(user.ID)
    if err != nil {
        response.Error(w, http.StatusInternalServerError, "gagal membuat token")
        return
    }

    response.JSON(w, http.StatusOK, map[string]interface{}{
        "message": "Login berhasil",
        "token":   token,
        "user": map[string]interface{}{
            "id":    user.ID,
            "name":  user.Name,
            "email": user.Email,
        },
    })
}
