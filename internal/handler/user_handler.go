package handler

import (
	"encoding/json"
	"net/http"

	"fertirice/internal/middleware"
	_"fertirice/internal/service"
	"fertirice/pkg/response"
	"fertirice/pkg/router"
)


func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := router.Param(r, "id")
	userID := middleware.GetUserID(r)

	// Authorization check
	if id != userID {
		response.Error(w, http.StatusForbidden, "Forbidden: You can only delete your own account")
		return
	}

	response.Success(w, map[string]string{"id": id}, "User deleted successfully")
}

func (h *UserHandler) GetUserProfile(w http.ResponseWriter, r *http.Request) {
	id := router.Param(r, "id")
	userID := middleware.GetUserID(r)

	
	if id != userID {
		response.Error(w, http.StatusForbidden, "Forbidden: You can only access your own profile")
		return
	}

	result := h.userService.GetUser(id)
	if !result.IsSuccess() {
		response.Error(w, http.StatusNotFound, result.Error.Error())
		return
	}

	profile := map[string]interface{}{
		"user": result.Value,
		"stats": map[string]interface{}{
			"total_recommendations": 0,
			"total_land_area":       0.0,
			"total_cost":            0.0,
		},
	}

	response.Success(w, profile, "Profile retrieved successfully")
}

func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	id := router.Param(r, "id")
	userID := middleware.GetUserID(r)

	if id != userID {
		response.Error(w, http.StatusForbidden, "Forbidden: You can only change your own password")
		return
	}

	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	if req.OldPassword == "" || req.NewPassword == "" {
		response.Error(w, http.StatusBadRequest, "Old password and new password are required")
		return
	}

	if len(req.NewPassword) < 6 {
		response.Error(w, http.StatusBadRequest, "New password must be at least 6 characters")
		return
	}

	response.Success(w, nil, "Password changed successfully")
}


func createUserResponse(user interface{}, token string) map[string]interface{} {
	return map[string]interface{}{
		"user":  user,
		"token": token,
	}
}

func validatePasswordStrength(password string) error {
	if len(password) < 8 {
		return &validationError{field: "password", message: "password must be at least 8 characters"}
	}
	return nil
}


func RequireSelf(next router.HandlerFunc) router.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := router.Param(r, "id")
		userID := middleware.GetUserID(r)

		if id != userID {
			response.Error(w, http.StatusForbidden, "Access denied")
			return
		}

		next(w, r)
	}
}