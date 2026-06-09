package handler

import (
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

type TrackHandler struct {
	Track service.TrackService
}

func NewTrackHandler(track service.TrackService) *TrackHandler {
	return &TrackHandler{
		Track: track,
	}
}

func (h *TrackHandler) GetTracks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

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

	tracks, err := h.Track.GetTracks(ctx, page, limit)
	if err != nil {
		log.Printf("error getting tracks: %v", err)
		u.WriteError(w, http.StatusInternalServerError, "error getting tracks")
		return
	}

	length := len(tracks)

	tracksResp := make([]m.Track, length)
	for i, track := range tracks {
		tracksResp[i] = m.Track{
			ID:        track.ID,
			Title:     track.Title,
			ArtistID:  track.ArtistID,
			AlbumID:   track.AlbumID,
			GenreID:   track.GenreID,
			Duration:  track.Duration,
			Source:    track.Source,
			IsActive:  track.IsActive,
			CreatedAt: track.CreatedAt,
			UpdatedAt: track.UpdatedAt,
		}
	}

	u.WriteJSON(w, http.StatusOK, tracksResp)
}

func (h *TrackHandler) GetTrack(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	trackID, err := strconv.ParseInt(chi.URLParam(r, "track_id"), 10, 64)
	if err != nil {
		log.Printf("invalid track id: %v", trackID)
		u.WriteError(w, http.StatusBadRequest, "invalid track id")
		return
	}

	track, err := h.Track.GetTrack(ctx, trackID)
	if err != nil {
		switch {
		case errors.Is(err, m.ErrNotFound):
			log.Printf("track not found: %v", trackID)
			u.WriteError(w, http.StatusNotFound, "track not found")

		case errors.Is(err, m.ErrInvalidID):
			log.Printf("invalid track id: %v", trackID)
			u.WriteError(w, http.StatusBadRequest, "invalid track id")

		default:
			log.Printf("error getting track: %v", err)
			u.WriteError(w, http.StatusInternalServerError, err.Error())
		}

		return
	}

	trackResp := m.Track{
		ID:        track.ID,
		Title:     track.Title,
		ArtistID:  track.ArtistID,
		AlbumID:   track.AlbumID,
		GenreID:   track.GenreID,
		Duration:  track.Duration,
		Source:    track.Source,
		IsActive:  track.IsActive,
		CreatedAt: track.CreatedAt,
		UpdatedAt: track.UpdatedAt,
	}

	u.WriteJSON(w, http.StatusOK, trackResp)
}

// GET /api/v1/tracks/search?q=weeknd&page=1&limit=20
func (h *TrackHandler) SearchTracks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	name := r.URL.Query().Get("q")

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

	tracks, err := h.Track.GetTrackByName(ctx, name, page, limit)
	if err != nil {
		log.Printf("error getting tracks: %v", err)
		u.WriteError(w, http.StatusInternalServerError, "error getting tracks")
		return
	}

	u.WriteJSON(w, http.StatusOK, tracks)
}

func (h *TrackHandler) PlayTrack(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := u.GetUserID(ctx)
	if !ok {
		log.Printf("error getting user id from context")
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	subscriptionType, ok := u.GetUserSubscriptionType(ctx)
	if !ok {
		log.Printf("error getting user subscription type from context")
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	trackID, err := strconv.ParseInt(chi.URLParam(r, "track_id"), 10, 64)
	if err != nil || trackID <= 0 {
		log.Printf("invalid track id: %s", chi.URLParam(r, "id"))
		u.WriteError(w, http.StatusBadRequest, "invalid track id")
		return
	}

	track, err := h.Track.PlayTrack(ctx, userID, trackID, subscriptionType)
	if err != nil {
		switch {
		case errors.Is(err, m.ErrNotFound):
			log.Printf("track not found: %d", trackID)
			u.WriteError(w, http.StatusNotFound, "track not found")

		case errors.Is(err, m.ErrInvalidID):
			log.Printf("invalid track id: %d", trackID)
			u.WriteError(w, http.StatusBadRequest, "invalid track id")

		case errors.Is(err, m.ErrDailyListeningLimitExceeded):
			log.Printf("daily listening limit exceeded for user: %d", userID)
			u.WriteError(w, http.StatusTooManyRequests, "daily listening limit exceeded")

		default:
			log.Printf("error playing track: %v", err)
			u.WriteError(w, http.StatusInternalServerError, "internal server error")
		}

		return
	}

	trackResp := dto.TrackPlayResponse{
		ID:     track.ID,
		Title:  track.Title,
		Source: track.Source,
	}

	u.WriteJSON(w, http.StatusOK, trackResp)
}
