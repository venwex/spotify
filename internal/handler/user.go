package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/venwex/spotify/internal/dto"
	m "github.com/venwex/spotify/internal/models"
	"github.com/venwex/spotify/internal/service"
	u "github.com/venwex/spotify/internal/utils"
)

type UserHandler struct {
	User service.UserService
}

func NewUserHandler(user service.UserService) *UserHandler {
	return &UserHandler{
		User: user,
	}
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := u.GetUserID(ctx)
	if !ok {
		log.Printf("error getting userID from context")
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := h.User.GetUser(ctx, userID)
	if err != nil {
		switch {
		case errors.Is(err, m.ErrInvalidID):
			log.Printf("invalid user id: %v", err)
			u.WriteError(w, http.StatusBadRequest, "invalid user id")

		case errors.Is(err, m.ErrNotFound):
			log.Printf("user not found: %v", err)
			u.WriteError(w, http.StatusNotFound, "user not found")

		default:
			log.Printf("error getting user: %v", err)
			u.WriteError(w, http.StatusInternalServerError, "internal server error")
		}

		return
	}

	userResp := dto.UserResponse{
		ID:               userID,
		Email:            user.Email,
		Username:         user.Username,
		Role:             user.Role,
		SubscriptionType: user.SubscriptionType,
		CreatedAt:        user.CreatedAt,
		UpdatedAt:        user.UpdatedAt,
	}

	u.WriteJSON(w, http.StatusOK, userResp)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := u.GetUserID(ctx)
	if !ok {
		log.Printf("error getting userID from context")
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("error decoding body: %s", err)
		u.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err := h.User.UpdateUser(ctx, userID, req.Username)
	if err != nil {
		switch {
		case errors.Is(err, m.ErrInvalidID):
			log.Printf("invalid user id: %s", err)
			u.WriteError(w, http.StatusBadRequest, "invalid id")

		case errors.Is(err, m.ErrInvalidCredentials):
			log.Printf("invalid user credentials (username): %s", err)
			u.WriteError(w, http.StatusBadRequest, "invalid username")

		case errors.Is(err, m.ErrNotFound):
			log.Printf("user not found: %s", err)
			u.WriteError(w, http.StatusNotFound, "user not found")

		default:
			log.Printf("error updating user: %v", err)
			u.WriteError(w, http.StatusInternalServerError, "internal server error")
		}

		return
	}

	u.WriteJSON(w, http.StatusOK, "user updated successfully")
}
