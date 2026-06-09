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

type PlaylistHandler struct {
	Playlist service.PlaylistService
}

func NewPlaylistHandler(playlist service.PlaylistService) *PlaylistHandler {
	return &PlaylistHandler{Playlist: playlist}
}

func (h *PlaylistHandler) CreatePlaylist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := u.GetUserID(ctx)
	if !ok {
		log.Printf("error getting user ID: %v", userID)
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	subscriptionType, ok := u.GetUserSubscriptionType(ctx)
	if !ok {
		log.Printf("error getting user subscription type: %v", subscriptionType)
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.CreatePlaylistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("error decoding request: %v", err)
		u.WriteError(w, http.StatusBadRequest, "bad request")
		return
	}
	req.UserID = userID
	req.SubscriptionType = subscriptionType

	playlist, err := h.Playlist.CreatePlaylist(ctx, req)
	if err != nil {
		switch {
		case errors.Is(err, m.ErrInvalidPlaylistName):
			log.Printf("invalid playlist name: %v", err)
			u.WriteError(w, http.StatusBadRequest, "invalid playlist name")

		case errors.Is(err, m.ErrPlaylistLimitExceeded):
			log.Printf("playlist limit exceeded: %v", err)
			u.WriteError(w, http.StatusBadRequest, "playlist limit exceeded")

		default:
			log.Printf("error creating playlist: %v", err)
			u.WriteError(w, http.StatusInternalServerError, "internal error")
		}

		return
	}

	resp := dto.CreatePlaylistResponse{
		ID:    playlist.ID,
		Title: playlist.Title,
	}

	u.WriteJSON(w, http.StatusCreated, resp)
}

func (h *PlaylistHandler) GetPlaylists(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := u.GetUserID(ctx)
	if !ok {
		log.Printf("error getting user ID: %v", userID)
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	playlists, err := h.Playlist.GetPlaylists(ctx, userID)
	if err != nil {
		log.Printf("error getting playlists: %v", err)
		u.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	u.WriteJSON(w, http.StatusOK, playlists)
}

// r.Get("/{playlist_id}", a)
func (h *PlaylistHandler) GetPlaylistByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := u.GetUserID(ctx)
	if !ok {
		log.Printf("error getting user ID: %v", userID)
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	playlistID, err := strconv.ParseInt(chi.URLParam(r, "playlist_id"), 10, 64)
	if err != nil || playlistID <= 0 {
		log.Printf("invalid playlist ID: %v", playlistID)
		u.WriteError(w, http.StatusBadRequest, "invalid playlist id")
		return
	}

	playlist, err := h.Playlist.GetPlaylistByID(ctx, userID, playlistID)
	if err != nil {
		switch {
		case errors.Is(err, m.ErrPlaylistNotFound):
			log.Printf("playlist not found: %v", err)
			u.WriteError(w, http.StatusNotFound, "playlist not found")

		default:
			log.Printf("error getting playlist: %v", err)
			u.WriteError(w, http.StatusInternalServerError, "internal error")
		}

		return
	}

	u.WriteJSON(w, http.StatusOK, playlist)
}

func (h *PlaylistHandler) UpdatePlaylist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := u.GetUserID(ctx)
	if !ok {
		log.Printf("error getting user ID: %v", userID)
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	playlistID, err := strconv.ParseInt(chi.URLParam(r, "playlist_id"), 10, 64)
	if err != nil || playlistID <= 0 {
		log.Printf("invalid playlist ID: %v", playlistID)
		u.WriteError(w, http.StatusBadRequest, "invalid playlist id")
		return
	}

	var req dto.UpdatePlaylistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("error decoding request: %v", err)
		u.WriteError(w, http.StatusBadRequest, "bad request")
		return
	}
	req.UserID = userID
	req.PlaylistID = playlistID

	playlist, err := h.Playlist.UpdatePlaylist(ctx, req)
	if err != nil {
		switch {
		case errors.Is(err, m.ErrPlaylistNotFound):
			log.Printf("playlist not found: %v", err)
			u.WriteError(w, http.StatusNotFound, "playlist not found")

		case errors.Is(err, m.ErrInvalidPlaylistName):
			log.Printf("invalid playlist name: %v", err)
			u.WriteError(w, http.StatusBadRequest, "invalid playlist name")

		default:
			log.Printf("error getting playlist: %v", err)
			u.WriteError(w, http.StatusInternalServerError, "internal error")
		}

		return
	}

	resp := dto.UpdatePlaylistResponse{
		ID:          playlist.ID,
		Title:       playlist.Title,
		Description: playlist.Description,
	}

	u.WriteJSON(w, http.StatusOK, resp)
}

func (h *PlaylistHandler) DeletePlaylist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := u.GetUserID(ctx)
	if !ok {
		log.Printf("error getting user ID: %v", userID)
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	playlistID, err := strconv.ParseInt(chi.URLParam(r, "playlist_id"), 10, 64)
	if err != nil || playlistID <= 0 {
		log.Printf("invalid playlist ID: %v", playlistID)
		u.WriteError(w, http.StatusBadRequest, "invalid playlist id")
		return
	}

	if err := h.Playlist.DeletePlaylist(ctx, userID, playlistID); err != nil {
		log.Printf("error deleting playlist: %v", err)
		u.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	u.WriteJSON(w, http.StatusNoContent, nil)
}

func (h *PlaylistHandler) GetTracksFromPlaylist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := u.GetUserID(ctx)
	if !ok {
		log.Printf("error getting user ID: %v", userID)
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	playlistID, err := strconv.ParseInt(chi.URLParam(r, "playlist_id"), 10, 64)
	if err != nil || playlistID <= 0 {
		log.Printf("invalid playlist ID: %v", playlistID)
		u.WriteError(w, http.StatusBadRequest, "invalid playlist id")
		return
	}

	tracks, err := h.Playlist.GetTracksFromPlaylist(ctx, userID, playlistID)
	if err != nil {
		switch {
		case errors.Is(err, m.ErrPlaylistNotFound):
			log.Printf("playlist not found: %v", err)
			u.WriteError(w, http.StatusNotFound, "playlist not found")

		default:
			log.Printf("error getting tracks from playlist: %v", err)
			u.WriteError(w, http.StatusInternalServerError, "internal error")
		}

		return
	}

	u.WriteJSON(w, http.StatusOK, tracks)
}

// /api/v1/playlists/{playlist_id}/tracks/{track_id} - добавляем трек в определенный плейлист
func (h *PlaylistHandler) AddTrackToPlaylist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := u.GetUserID(ctx)
	if !ok {
		log.Printf("error getting user ID: %v", userID)
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	playlistID, err := strconv.ParseInt(chi.URLParam(r, "playlist_id"), 10, 64)
	if err != nil || playlistID <= 0 {
		log.Printf("invalid playlist ID: %v", playlistID)
		u.WriteError(w, http.StatusBadRequest, "invalid playlist id")
		return
	}

	trackID, err := strconv.ParseInt(chi.URLParam(r, "track_id"), 10, 64)
	if err != nil || trackID <= 0 {
		log.Printf("invalid track ID: %v", trackID)
		u.WriteError(w, http.StatusBadRequest, "invalid track id")
		return
	}

	if err := h.Playlist.AddTrackToPlaylist(ctx, userID, playlistID, trackID); err != nil {
		switch {
		case errors.Is(err, m.ErrPlaylistNotFound):
			u.WriteError(w, http.StatusNotFound, "playlist not found")
		case errors.Is(err, m.ErrNotFound), errors.Is(err, m.ErrTrackNotFound):
			u.WriteError(w, http.StatusNotFound, "track not found")
		default:
			log.Printf("error adding track to playlist: %v", err)
			u.WriteError(w, http.StatusInternalServerError, "internal error")
		}

		return
	}

	u.WriteJSON(w, http.StatusCreated, "successfully added track")
}

func (h *PlaylistHandler) DeleteTrackFromPlaylist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID, ok := u.GetUserID(ctx)
	if !ok {
		u.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	playlistID, err := strconv.ParseInt(chi.URLParam(r, "playlist_id"), 10, 64)
	if err != nil || playlistID <= 0 {
		u.WriteError(w, http.StatusBadRequest, "invalid playlist id")
		return
	}

	trackID, err := strconv.ParseInt(chi.URLParam(r, "track_id"), 10, 64)
	if err != nil || trackID <= 0 {
		u.WriteError(w, http.StatusBadRequest, "invalid track id")
		return
	}

	if err := h.Playlist.DeleteTrackFromPlaylist(ctx, userID, playlistID, trackID); err != nil {
		switch {
		case errors.Is(err, m.ErrPlaylistNotFound):
			log.Printf("playlist not found: %v", err)
			u.WriteError(w, http.StatusNotFound, "playlist not found")

		case errors.Is(err, m.ErrTrackNotFound):
			log.Printf("track not found: %v", err)
			u.WriteError(w, http.StatusNotFound, "track not found in playlist")

		default:
			log.Printf("error deleting track from playlist: %v", err)
			u.WriteError(w, http.StatusInternalServerError, "internal error")
		}

		return
	}

	u.WriteJSON(w, http.StatusNoContent, nil)
}
