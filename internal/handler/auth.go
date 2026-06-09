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

type AuthHandler struct {
	Auth service.AuthService
}

func NewAuthHandler(auth service.AuthService) *AuthHandler {
	return &AuthHandler{
		Auth: auth,
	}
}

func (h *AuthHandler) SignUp(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req dto.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("error decoding request: %v", err)
		u.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	defer r.Body.Close()

	resp, err := h.Auth.Register(ctx, req)
	if err != nil {
		log.Printf("error registering user: %v", err)
		switch {
		case errors.Is(err, m.ErrInvalidCredentials):
			log.Printf("invalid credentials: %v", err)
			u.WriteError(w, http.StatusBadRequest, "invalid credentials")

		case errors.Is(err, m.ErrInvalidPassword):
			log.Printf("invalid password: %v", err)
			u.WriteError(w, http.StatusBadRequest, "invalid password")

		case errors.Is(err, m.ErrUserAlreadyExists):
			log.Printf("user already exists: %v", err)
			u.WriteError(w, http.StatusConflict, "user already exists")

		default:
			log.Printf("error registering user: %v", err)
			u.WriteError(w, http.StatusInternalServerError, err.Error())
		}

		return
	}

	userResp := dto.UserResponse{
		ID:               resp.ID,
		Email:            resp.Email,
		Username:         resp.Username,
		Role:             resp.Role,
		SubscriptionType: resp.SubscriptionType,
		CreatedAt:        resp.CreatedAt,
		UpdatedAt:        resp.UpdatedAt,
	}

	u.WriteJSON(w, http.StatusCreated, userResp)
}

func (h *AuthHandler) SignIn(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("error decoding request: %v", err)
		u.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	tokens, err := h.Auth.Login(ctx, req)
	if err != nil {
		switch {
		case errors.Is(err, m.ErrInvalidCredentials):
			log.Printf("invalid credentials: %v", err)
			u.WriteError(w, http.StatusUnauthorized, err.Error())

		case errors.Is(err, m.ErrInvalidPassword):
			log.Printf("invalid password: %v", err)
			u.WriteError(w, http.StatusUnauthorized, err.Error())

		case errors.Is(err, m.ErrNotFound):
			log.Printf("user not found: %v", err)
			u.WriteError(w, http.StatusNotFound, err.Error())

		default:
			log.Printf("error login user: %v", err)
			u.WriteError(w, http.StatusInternalServerError, "internal server error")
		}

		return
	}

	u.WriteJSON(w, http.StatusOK, tokens)
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req dto.RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("error decoding request: %v", err)
		u.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	tokens, err := h.Auth.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		switch {
		case errors.Is(err, m.ErrInvalidToken):
			log.Printf("invalid token: %v", err)
			u.WriteError(w, http.StatusBadRequest, "refresh token is required")

		case errors.Is(err, m.ErrNotFound):
			log.Printf("user not found: %v", err)
			u.WriteError(w, http.StatusUnauthorized, "invalid or expired refresh token")

		default:
			log.Printf("error refreshing token: %v", err)
			u.WriteError(w, http.StatusInternalServerError, "internal server error")
		}

		return
	}

	u.WriteJSON(w, http.StatusOK, tokens)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req dto.LogoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("error decoding request: %v", err)
		u.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.Auth.LogOut(ctx, req.RefreshToken); err != nil {
		switch {
		case errors.Is(err, m.ErrInvalidToken):
			log.Printf("invalid token: %v", err)
			u.WriteError(w, http.StatusBadRequest, "refresh token is required")

		case errors.Is(err, m.ErrNotFound):
			log.Printf("token not found: %v", err)
			u.WriteError(w, http.StatusNotFound, "invalid or expired refresh token")

		default:
			log.Printf("error logging out user: %v", err)
			u.WriteError(w, http.StatusInternalServerError, "internal server error")
		}

		return
	}

	u.WriteJSON(w, http.StatusNoContent, nil)
}
