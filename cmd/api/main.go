package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	swaggerDocs "github.com/venwex/spotify/docs"
	"github.com/venwex/spotify/internal/auth"
	"github.com/venwex/spotify/internal/cache"
	"github.com/venwex/spotify/internal/config"
	"github.com/venwex/spotify/internal/handler"
	"github.com/venwex/spotify/internal/middleware"
	"github.com/venwex/spotify/internal/repository"
	"github.com/venwex/spotify/internal/service"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Printf("error loading config: %v", err)
		return
	}

	redisClient, err := cache.NewRedisClient(cfg.Redis.Host, cfg.Redis.Port)
	if err != nil {
		log.Printf("error creating redis client: %v", err)
		return
	}

	redis := cache.NewRedisCache(redisClient)

	db, err := initDB(cfg)
	if err != nil {
		log.Printf("error initializing db: %v", err)
		return
	}
	defer redisClient.Close()
	defer db.Close()

	tokenManager := auth.NewTokenManager(cfg.JWT.Secret, cfg.JWT.Issuer, cfg.JWT.AccessTokenTTL, cfg.JWT.RefreshTokenTTL)

	repo := repository.NewRepository(db)
	svc := service.NewService(repo, tokenManager, redis, cfg)
	h := handler.NewHandler(svc)

	r := chi.NewRouter()
	r.Get("/swagger", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/index.html", http.StatusTemporaryRedirect)
	})
	r.Get("/swagger/doc.json", swaggerDocs.ServeJSON)
	r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("/swagger/doc.json")))

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Use(middleware.Logging)

			r.Post("/sign-up", h.Auth.SignUp) // register
			r.Post("/sign-in", h.Auth.SignIn) // login
			r.Post("/refresh", h.Auth.RefreshToken)
			r.Post("/sign-out", h.Auth.Logout)
		})

		r.Route("/users/me", func(r chi.Router) {
			r.Use(middleware.Logging)
			r.Use(middleware.AuthMiddleware(tokenManager))

			r.Get("/", h.User.GetUser)
			r.Patch("/", h.User.UpdateUser)
		})

		r.Route("/tracks", func(r chi.Router) { // в целом список песен, можно реализовать рекомендации
			r.Use(middleware.Logging)
			r.Use(middleware.AuthMiddleware(tokenManager))

			r.Get("/", h.Track.GetTracks) // должна быть пагинация
			r.Get("/{track_id}", h.Track.GetTrack)
			r.Get("/search", h.Track.SearchTracks)        // вроде должны быть query params
			r.Post("/{track_id}/play", h.Track.PlayTrack) // сыграть песню
		})

		r.Route("/playlists", func(r chi.Router) { // playlist and songs inside playlist
			r.Use(middleware.Logging)
			r.Use(middleware.AuthMiddleware(tokenManager))

			r.Get("/", h.Playlist.GetPlaylists)
			r.Get("/{playlist_id}", h.Playlist.GetPlaylistByID)
			r.Post("/", h.Playlist.CreatePlaylist)
			r.Put("/{playlist_id}", h.Playlist.UpdatePlaylist)
			r.Delete("/{playlist_id}", h.Playlist.DeletePlaylist)
			r.Get("/{playlist_id}/tracks", h.Playlist.GetTracksFromPlaylist)
			r.Post("/{playlist_id}/tracks/{track_id}", h.Playlist.AddTrackToPlaylist)
			r.Delete("/{playlist_id}/tracks/{track_id}", h.Playlist.DeleteTrackFromPlaylist)
		})

		r.Route("/favorites", func(r chi.Router) { // favorites
			r.Use(middleware.Logging)
			r.Use(middleware.AuthMiddleware(tokenManager))

			r.Get("/tracks", h.Fav.GetFavoriteTracks)
			r.Post("/tracks/{track_id}", h.Fav.AddFavoriteTrack)
			r.Delete("/tracks/{track_id}", h.Fav.DeleteFavoriteTrack)
		})

		r.Route("/admin", func(r chi.Router) { // have to implement RBAC middleware only for admins. по идее роутов не так много, можно и вручную в каждом хэндлере проверять чтобы не оборачивать в лишний слой каждый хэндлер
			r.Use(middleware.Logging)
			r.Use(middleware.AuthMiddleware(tokenManager))

			r.Post("/tracks", h.Admin.AddTrack)
			r.Put("/tracks/{track_id}", h.Admin.UpdateTrack)
			r.Delete("/tracks/{track_id}", h.Admin.DeleteTrack)
			r.Patch("/users/{user_id}/subscription", h.Admin.ChangeSubscription) // change user's subscription type
		})
	})

	log.Fatal(http.ListenAndServe(":8080", r))
}

func initDB(cfg *config.Config) (*sqlx.DB, error) {
	db, err := sqlx.Connect("postgres", cfg.DB.DSN())
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
		return nil, err
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
		return nil, err
	}

	return db, nil
}
