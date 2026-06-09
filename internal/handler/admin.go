package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/venwex/spotify/internal/dto"
	m "github.com/venwex/spotify/internal/models"
	"github.com/venwex/spotify/internal/service"
	u "github.com/venwex/spotify/internal/utils"
)

type AdminHandler struct {
	Admin service.AdminService
}

func NewAdminHandler(admin service.AdminService) *AdminHandler {
	return &AdminHandler{Admin: admin}
}

func (h *AdminHandler) AddTrack(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	role, ok := u.GetUserRole(ctx)
	if !ok {
		log.Printf("error getting user role from context")
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if role != m.RoleAdmin {
		log.Printf("role mismatch, expected: %d, got: %d", m.RoleAdmin, role)
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.AddTrackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("error decoding add track request: %v", err)
		u.WriteError(w, http.StatusBadRequest, "bad request")
		return
	}

	track, err := h.Admin.AddTrack(ctx, req)
	if err != nil {
		switch {
		case errors.Is(err, m.ErrInvalidTrackName):
			log.Printf("invalid track name: %v", err)
			u.WriteError(w, http.StatusBadRequest, "invaid track name")

		case errors.Is(err, m.ErrInvalidTrackSource):
			log.Printf("invalid track source: %v", err)
			u.WriteError(w, http.StatusBadRequest, "invalid track source")

		case errors.Is(err, m.ErrInvalidTrackDuration):
			log.Printf("invalid track duration: %v", err)
			u.WriteError(w, http.StatusBadRequest, "invalid track duration")

		case errors.Is(err, m.ErrArtistNotFound):
			log.Printf("Artist not found: %v", err)
			u.WriteError(w, http.StatusBadRequest, "artist not found")

		case errors.Is(err, m.ErrAlbumNotFound):
			log.Printf("Album not found: %v", err)
			u.WriteError(w, http.StatusBadRequest, "album not found")

		case errors.Is(err, m.ErrGenreNotFound):
			log.Printf("Genre not found: %v", err)
			u.WriteError(w, http.StatusBadRequest, "genre not found")

		default:
			log.Printf("error adding track: %v", err)
			u.WriteError(w, http.StatusBadRequest, "bad request")
		}

		return
	}

	resp := dto.AddTrackResponse{
		ID:       track.ID,
		Title:    track.Title,
		ArtistID: track.ArtistID,
		AlbumID:  track.AlbumID,
		GenreID:  track.GenreID,
		Duration: track.Duration,
		Source:   track.Source,
	}

	u.WriteJSON(w, http.StatusCreated, resp)
}

func (h *AdminHandler) UpdateTrack(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	role, ok := u.GetUserRole(ctx)
	if !ok {
		log.Printf("error getting user role from context")
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if role != m.RoleAdmin {
		log.Printf("role mismatch, expected: %d, got: %d", m.RoleAdmin, role)
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.UpdateTrackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("error decoding update track request: %v", err)
		u.WriteError(w, http.StatusBadRequest, "bad request")
		return
	}

	trackID, err := strconv.ParseInt(chi.URLParam(r, "track_id"), 10, 64)
	if err != nil || trackID <= 0 {
		log.Printf("error parsing track id: %v", err)
		u.WriteError(w, http.StatusBadRequest, "invalid track id")
		return
	}
	req.ID = trackID

	track, err := h.Admin.UpdateTrack(ctx, req)
	if err != nil {
		switch {
		case errors.Is(err, m.ErrInvalidTrackName):
			log.Printf("invalid track name: %v", err)
			u.WriteError(w, http.StatusBadRequest, "invaid track name")

		case errors.Is(err, m.ErrInvalidTrackSource):
			log.Printf("invalid track source: %v", err)
			u.WriteError(w, http.StatusBadRequest, "invalid track source")

		case errors.Is(err, m.ErrInvalidTrackDuration):
			log.Printf("invalid track duration: %v", err)
			u.WriteError(w, http.StatusBadRequest, "invalid track duration")

		case errors.Is(err, m.ErrArtistNotFound):
			log.Printf("Artist not found: %v", err)
			u.WriteError(w, http.StatusBadRequest, "artist not found")

		case errors.Is(err, m.ErrAlbumNotFound):
			log.Printf("Album not found: %v", err)
			u.WriteError(w, http.StatusBadRequest, "album not found")

		case errors.Is(err, m.ErrGenreNotFound):
			log.Printf("Genre not found: %v", err)
			u.WriteError(w, http.StatusBadRequest, "genre not found")

		default:
			log.Printf("error updating track: %v", err)
			u.WriteError(w, http.StatusBadRequest, "bad request")
		}

		return
	}

	resp := dto.UpdateTrackResponse{
		ID:       track.ID,
		Title:    track.Title,
		ArtistID: track.ArtistID,
		AlbumID:  track.AlbumID,
		GenreID:  track.GenreID,
		Duration: track.Duration,
		Source:   track.Source,
	}

	u.WriteJSON(w, http.StatusOK, resp)
}

func (h *AdminHandler) DeleteTrack(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	role, ok := u.GetUserRole(ctx)
	if !ok {
		log.Printf("error getting user role from context")
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if role != m.RoleAdmin {
		log.Printf("role mismatch, expected: %d, got: %d", m.RoleAdmin, role)
		u.WriteError(w, http.StatusForbidden, "forbidden")
		return
	}

	trackID, err := strconv.ParseInt(chi.URLParam(r, "track_id"), 10, 64)
	if err != nil {
		log.Printf("error parsing track id: %v", err)
		u.WriteError(w, http.StatusBadRequest, "bad request")
		return
	}

	if err := h.Admin.DeleteTrack(ctx, trackID); err != nil {
		switch {
		case errors.Is(err, m.ErrTrackNotFound):
			log.Printf("track not found: %v", err)
			u.WriteError(w, http.StatusBadRequest, "track not found")

		default:
			log.Printf("error deleting track: %v", err)
			u.WriteError(w, http.StatusBadRequest, "bad request")
		}

		return
	}
}

func (h *AdminHandler) ChangeSubscription(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	role, ok := u.GetUserRole(ctx)
	if !ok {
		log.Printf("error getting user role from context")
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if role != m.RoleAdmin {
		log.Printf("role mismatch, expected: %d, got: %d", m.RoleAdmin, role)
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	userID, err := strconv.ParseInt(chi.URLParam(r, "user_id"), 10, 64)
	if err != nil {
		log.Printf("error parsing user id: %v", err)
		u.WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	var req dto.ChangeSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("error decoding update subscription request: %v", err)
		u.WriteError(w, http.StatusBadRequest, "bad request")
		return
	}
	req.UserID = userID

	if err := h.Admin.ChangeSubscription(ctx, req); err != nil {
		switch {
		case errors.Is(err, m.ErrNotFound):
			log.Printf("user not found: %v", err)
			u.WriteError(w, http.StatusBadRequest, "user not found")

		case errors.Is(err, m.ErrInvalidSubscriptionType):
			log.Printf("invalid subscription type: %v", err)
			u.WriteError(w, http.StatusBadRequest, "subscription_type must be free or premium")

		default:
			log.Printf("error updating subscription: %v", err)
			u.WriteError(w, http.StatusBadRequest, "bad request")
		}

		return
	}

	u.WriteJSON(w, http.StatusNoContent, nil)
}
