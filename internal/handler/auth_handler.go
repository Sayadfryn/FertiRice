package handler

import (
	"encoding/json"
	"fertirice/internal/middleware"
	"fertirice/internal/service"
	"fertirice/pkg/response"
	"fertirice/pkg/router"
	"net/http"
)


type AuthHandler struct {
	userService *service.UserService
}

type UserHandler struct {
	userService *service.UserService
}


func NewAuthHandler(userService *service.UserService) *AuthHandler {
	return &AuthHandler{userService: userService}
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}


func decodeJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func validateRegisterRequest(req registerRequest) error {
	if req.Username == "" {
		return errFieldRequired("username")
	}
	if req.Email == "" {
		return errFieldRequired("email")
	}
	if req.Password == "" {
		return errFieldRequired("password")
	}
	if len(req.Password) < 6 {
		return errMinLength("password", 6)
	}
	return nil
}

func validateLoginRequest(req loginRequest) error {
	if req.Email == "" {
		return errFieldRequired("email")
	}
	if req.Password == "" {
		return errFieldRequired("password")
	}
	return nil
}

func errFieldRequired(field string) error {
	return &validationError{field: field, message: field + " is required"}
}

func errMinLength(field string, min int) error {
	return &validationError{field: field, message: field + " must be at least " + string(rune(min)) + " characters"}
}

type validationError struct {
	field   string
	message string
}

func (e *validationError) Error() string {
	return e.message
}


type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}


func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	if err := validateRegisterRequest(req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	result := h.userService.Register(req.Username, req.Email, req.Password)

	if !result.IsSuccess() {
		response.Error(w, http.StatusBadRequest, result.Error.Error())
		return
	}

	response.Created(w, result.Value, "Registration successful")
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	if err := validateLoginRequest(req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	result := h.userService.Login(req.Email, req.Password)

	if !result.IsSuccess() {
		response.Error(w, http.StatusUnauthorized, result.Error.Error())
		return
	}

	response.Success(w, result.Value, "Login successful")
}


func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id := router.Param(r, "id")

	userID := middleware.GetUserID(r)

	if id != userID {
		response.Error(w, http.StatusForbidden, "Forbidden: You can only access your own data")
		return
	}

	result := h.userService.GetUser(id)

	if !result.IsSuccess() {
		response.Error(w, http.StatusNotFound, result.Error.Error())
		return
	}

	response.Success(w, result.Value, "User found")
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := router.Param(r, "id")

	userID := middleware.GetUserID(r)
	if id != userID {
		response.Error(w, http.StatusForbidden, "Forbidden: You can only update your own data")
		return
	}

	var updates map[string]interface{}
	if err := decodeJSON(r, &updates); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	result := h.userService.UpdateUser(id, updates)

	if !result.IsSuccess() {
		response.Error(w, http.StatusBadRequest, result.Error.Error())
		return
	}

	response.Success(w, result.Value, "User updated successfully")
}


func WithAuth(handler router.HandlerFunc) router.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := middleware.GetUserID(r)
		if userID == "" {
			response.Error(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		handler(w, r)
	}
}

func WithOwnerCheck(handler router.HandlerFunc) router.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := router.Param(r, "id")
		userID := middleware.GetUserID(r)

		if id != userID {
			response.Error(w, http.StatusForbidden, "Forbidden")
			return
		}

		handler(w, r)
	}
}

func ComposeHandlers(handler router.HandlerFunc, wrappers ...func(router.HandlerFunc) router.HandlerFunc) router.HandlerFunc {
	for i := len(wrappers) - 1; i >= 0; i-- {
		handler = wrappers[i](handler)
	}
	return handler
}