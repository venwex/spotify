package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	m "github.com/venwex/spotify/internal/models"
	"github.com/venwex/spotify/internal/service"
	u "github.com/venwex/spotify/internal/utils"
)

type FavHandler struct {
	Fav service.FavoriteService
}

func NewFavHandler(fav service.FavoriteService) *FavHandler {
	return &FavHandler{
		Fav: fav,
	}
}

func (h *FavHandler) AddFavoriteTrack(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := u.GetUserID(ctx)
	if !ok {
		log.Printf("error getting user ID from context: %v", userID)
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	trackID, err := strconv.ParseInt(chi.URLParam(r, "track_id"), 10, 64)
	if err != nil || trackID <= 0 {
		log.Printf("invalid track id: %v", err)
		u.WriteError(w, http.StatusBadRequest, "invalid track id")
		return
	}

	if err := h.Fav.AddFavoriteTrack(ctx, userID, trackID); err != nil {
		log.Printf("error adding favorite track: %v", err)

		if errors.Is(err, m.ErrTrackNotFound) {
			u.WriteError(w, http.StatusNotFound, "track not found")
			return
		}

		u.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	u.WriteJSON(w, http.StatusCreated, "successfully added favorite track")
}

// GET /api/v1/favorites/tracks?page=1&limit=10
func (h *FavHandler) GetFavoriteTracks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := u.GetUserID(ctx)
	if !ok {
		log.Printf("error getting user ID from context: %v", userID)
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	page := 1
	limit := 20

	pageParam := r.URL.Query().Get("page")
	if pageParam != "" {
		parsedPage, err := strconv.Atoi(pageParam)
		if err != nil || parsedPage <= 0 {
			log.Printf("invalid page parameter: %q", pageParam)
			u.WriteError(w, http.StatusBadRequest, "page must be a positive integer")
			return
		}

		page = parsedPage
	}

	limitParam := r.URL.Query().Get("limit")
	if limitParam != "" {
		parsedLimit, err := strconv.Atoi(limitParam)
		if err != nil || parsedLimit <= 0 {
			log.Printf("invalid limit parameter: %q", limitParam)
			u.WriteError(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}

		limit = parsedLimit
	}

	tracks, err := h.Fav.GetFavoriteTracks(ctx, userID, page, limit)
	if err != nil {
		log.Printf("error getting favorite tracks: %v", err)
		u.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	u.WriteJSON(w, http.StatusOK, tracks)
}

func (h *FavHandler) DeleteFavoriteTrack(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := u.GetUserID(ctx)
	if !ok {
		log.Printf("error getting user ID from context: %v", userID)
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	trackID, err := strconv.ParseInt(chi.URLParam(r, "track_id"), 10, 64)
	if err != nil || trackID <= 0 {
		log.Printf("invalid track id: %v", err)
		u.WriteError(w, http.StatusBadRequest, "invalid track id")
		return
	}

	if err := h.Fav.DeleteFavoriteTrack(ctx, userID, trackID); err != nil {
		log.Printf("error deleting favorite track: %v", err)

		if errors.Is(err, m.ErrTrackNotFound) {
			u.WriteError(w, http.StatusNotFound, "track not found")
			return
		}
		
		u.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	u.WriteJSON(w, http.StatusOK, "successfully deleted favorite track")
}
