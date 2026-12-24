// Command api is the Games Night HTTP API. It also serves the built web app.
package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nelsul/games-night/api/games"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

type Config struct {
	Addr        string
	DatabaseURL string
	PublicURL   string
	StaticDir   string
	// Where the Android APKs are (release.go), a volume deploys leave alone; empty: none served.
	AppsDir      string
	CookieSecure bool
	// The account service's internal API (accounts.go) and the token both sides share.
	AccountsURL   string
	AccountsToken string
	// Where the account service reaches Games Night (friend events), on the Docker network only.
	InternalAddr string
	Repo         string // owner/name on GitHub, for the contributors list
	// The Albums app's API (albums.go), for the photos of a Secret Santa exchange. Empty: no photos.
	AlbumsURL string
	// Cotinha's API (cotinha.go), for the Cotinha tab, and its address for links. Empty: no tab.
	CotinhaURL       string
	CotinhaPublicURL string
	// The phone apps (apps.go, push.go). Each part is off while its settings are empty.
	AppleTeamID       string   // universal links (apple-app-site-association)
	AndroidCertSHA256 []string // app links (assetlinks.json): the signing certificates' fingerprints
	APNsKey           string   // iOS pushes: the .p8 key's PEM text, its id and the team
	APNsKeyID         string
	APNsTeamID        string
	FCMServiceAccount string // Android pushes: the Firebase service account JSON
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func loadConfig() (Config, error) {
	c := Config{
		Addr:          env("ADDR", ":8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		PublicURL:     strings.TrimRight(env("PUBLIC_URL", "http://localhost:5173"), "/"),
		StaticDir:     os.Getenv("STATIC_DIR"),
		AppsDir:       os.Getenv("APPS_DIR"),
		CookieSecure:  env("COOKIE_SECURE", "false") == "true",
		AccountsURL:   os.Getenv("ACCOUNTS_INTERNAL_URL"),
		AccountsToken: os.Getenv("ACCOUNTS_TOKEN"),
		InternalAddr:  env("INTERNAL_ADDR", ":8081"),
		Repo:          env("GITHUB_REPO", "nelsul/games-night"),
		AlbumsURL:     os.Getenv("ALBUMS_URL"),
		CotinhaURL:    os.Getenv("COTINHA_URL"),
		// The tab's links open the real Cotinha.
		CotinhaPublicURL: strings.TrimRight(env("COTINHA_PUBLIC_URL", "https://cotinha.nelsul.com"), "/"),

		AppleTeamID:       strings.TrimSpace(os.Getenv("APPLE_TEAM_ID")),
		AndroidCertSHA256: certList(os.Getenv("ANDROID_CERT_SHA256")),
		APNsKey:           os.Getenv("APNS_KEY"),
		APNsKeyID:         strings.TrimSpace(os.Getenv("APNS_KEY_ID")),
		APNsTeamID:        strings.TrimSpace(os.Getenv("APNS_TEAM_ID")),
		FCMServiceAccount: os.Getenv("FCM_SERVICE_ACCOUNT"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	if c.AccountsURL == "" || c.AccountsToken == "" {
		return c, errNoAccounts
	}
	return c, nil
}

type App struct {
	cfg           Config
	db            *pgxpool.Pool
	accounts      Accounts
	links         linked
	seen          lastSeen
	hub           *Hub
	hosts         hostClocks
	bots          *botRunner
	work          *workRunner
	contributors  *contributorsCache
	feedbackLimit feedbackLimiter
	// albums is nil when ALBUMS_URL is empty: Secret Santa groups then have no photos.
	albums Albums
	// cotinha is nil when COTINHA_URL is empty: the Cotinha tab says it's unavailable.
	cotinha    Cotinha
	albumsIDs  albumsUsers
	santaDraws santaDraws
	santaHeals santaHeals
	// push sends the phone apps' notifications (notify.go); nil when APNs and FCM are both off.
	push *pushes
	// engines, when set, finds games instead of the registry (tests: games with a Glancer, or that panic).
	engines func(id string) (games.Engine, bool)
	// background is work that goes on after the answer (sending album invites again).
	background sync.WaitGroup
	log        *slog.Logger
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	// `games-night put-app <apk>`: puts the Android APK where the API serves it (release.go), then exits.
	if len(os.Args) > 1 && os.Args[1] == "put-app" {
		if err := runPutApp(log, os.Args[2:]); err != nil {
			log.Error("put-app", "err", err)
			os.Exit(1)
		}
		return
	}
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := connectDB(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	hubMigrations, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return err
	}
	if err := migrate(ctx, db, log, hubMigrations, "public", ""); err != nil {
		return fmt.Errorf("migrate hub: %w", err)
	}
	// Each game keeps its tables in its own schema, migrated as its own role.
	for _, e := range games.All() {
		if err := setupGameDB(ctx, db, e); err != nil {
			return fmt.Errorf("set up %s: %w", e.Info().ID, err)
		}
		if err := migrate(ctx, db, log, e.Migrations(), e.Info().ID, games.Role(e.Info().ID)); err != nil {
			return fmt.Errorf("migrate %s: %w", e.Info().ID, err)
		}
	}

	app := &App{cfg: cfg, db: db, accounts: newAccountsClient(cfg.AccountsURL, cfg.AccountsToken), hub: NewHub(), bots: newBotRunner(), work: newWorkRunner(), contributors: &contributorsCache{}, log: log}
	if cfg.AlbumsURL != "" {
		app.albums = newAlbumsClient(cfg.AlbumsURL)
	} else {
		log.Info("ALBUMS_URL not set: Secret Santa groups have no photos")
	}
	if cfg.CotinhaURL != "" {
		app.cotinha = newCotinhaClient(cfg.CotinhaURL)
	} else {
		log.Info("COTINHA_URL not set: the Cotinha tab says it is unavailable")
	}
	app.push = newPushesFromConfig(cfg, log)
	srv := &http.Server{Addr: cfg.Addr, Handler: app.routes(), ReadHeaderTimeout: 10 * time.Second}
	internal := &http.Server{Addr: cfg.InternalAddr, Handler: app.internalRoutes(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
		_ = internal.Shutdown(shutdown)
	}()
	app.settleAllRooms(ctx)
	app.wakeAllBots(ctx)
	app.startPushes(ctx)
	app.wakeAllWorkers(ctx)
	go func() {
		log.Info("internal API listening", "addr", cfg.InternalAddr)
		if err := internal.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("internal API", "err", err)
			stop()
		}
	}()
	log.Info("listening", "addr", cfg.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func connectDB(ctx context.Context, url string) (*pgxpool.Pool, error) {
	var lastErr error
	for i := 0; i < 30; i++ {
		db, err := pgxpool.New(ctx, url)
		if err == nil {
			if err = db.Ping(ctx); err == nil {
				return db, nil
			}
			db.Close()
		}
		lastErr = err
		time.Sleep(time.Second)
	}
	return nil, fmt.Errorf("connect to database: %w", lastErr)
}

// migrate applies every *.sql file in fsys not yet recorded in <schema>.schema_migrations,
// in name order, each in its own transaction. With a role (games), everything runs as it.
func migrate(ctx context.Context, db *pgxpool.Pool, log *slog.Logger, fsys fs.FS, schema, role string) error {
	asRole := func(tx pgx.Tx) error {
		if role == "" {
			return nil
		}
		_, err := tx.Exec(ctx, `SET LOCAL ROLE `+pgx.Identifier{role}.Sanitize())
		return err
	}
	table := pgx.Identifier{schema, "schema_migrations"}.Sanitize()
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if err := asRole(tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS `+table+` (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`)
		return err
	})
	if err != nil {
		return err
	}
	names, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		var exists bool
		if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM `+table+` WHERE name = $1)`, name).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		sql, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			if err := asRole(tx); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			_, err := tx.Exec(ctx, `INSERT INTO `+table+` (name) VALUES ($1)`, name)
			return err
		})
		if err != nil {
			return err
		}
		log.Info("migration applied", "schema", schema, "name", name)
	}
	return nil
}

func (a *App) routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RealIP, middleware.Recoverer)

	// The apps' link files, ahead of the web app's catch-all below.
	r.Get("/.well-known/apple-app-site-association", a.handleAppleAppSite)
	r.Get("/.well-known/assetlinks.json", a.handleAssetLinks)

	r.Route("/api", func(r chi.Router) {
		r.Use(middleware.Logger)
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"ok": "true"}) })
		r.Get("/games", a.handleListGames)
		r.Get("/contributors", a.handleContributors)
		r.Post("/session/forget", a.handleForgetSession)
		// The phone apps' newest builds and the Android APK (release.go): no session.
		r.Get("/app/release", a.handleAppRelease)
		r.Get("/app/android/{file}", a.handleAppFile)
		// Public: an invite link shows who invited you to what before you have an account.
		r.Get("/links/{token}", a.handleInvitePreview)
		// A Live Activity the server started reports its token with its own key (no session).
		r.Post("/live-activities", a.handleActivityKey)

		r.Group(func(r chi.Router) {
			r.Use(a.requireUser)
			r.Get("/me", a.handleMe)
			r.Post("/me/sync", a.handleSyncMe)
			r.Get("/me/ws", a.handleUserSocket)
			r.Get("/me/widget", a.handleWidget)
			r.Get("/cotinha", a.handleCotinha)
			r.Get("/me/matches", a.handleMyMatches)
			r.Get("/me/achievements", a.handleMyAchievements)
			r.Post("/me/achievements/seen", a.handleSeenAchievements)
			r.Get("/games/{id}/ranking", a.handleRanking)
			r.Post("/me/devices", a.handleAddDevice)
			r.Delete("/me/devices/{token}", a.handleRemoveDevice)
			r.Get("/inbox", a.handleInbox)
			r.Get("/users/{id}", a.handleGetUser)

			r.Post("/invites/{id}/decline", a.handleDeclineInvite)

			r.Post("/feedback", a.handleSendFeedback)
			r.Route("/admin", func(r chi.Router) {
				r.Use(a.requireAdmin)
				r.Get("/feedback", a.handleListFeedback)
				r.Post("/feedback/{id}/done", a.handleFinishFeedback)
				r.Delete("/feedback/{id}", a.handleDeleteFeedback)
				r.Get("/stats", a.handleAdminStats)
				r.Get("/games", a.handleAdminGames)
				r.Put("/games/{id}/maintenance", a.handleStartMaintenance)
				r.Delete("/games/{id}/maintenance", a.handleEndMaintenance)
			})
			r.Get("/secret-santas", a.handleListSantas)
			r.Post("/secret-santas", a.handleCreateSanta)
			r.Get("/secret-santas/{id}", a.handleGetSanta)
			r.Patch("/secret-santas/{id}", a.handleUpdateSanta)
			r.Delete("/secret-santas/{id}", a.handleDeleteSanta)
			r.Post("/secret-santas/{id}/join", a.handleJoinSanta)
			r.Post("/secret-santas/{id}/leave", a.handleLeaveSanta)
			r.Delete("/secret-santas/{id}/members/{userId}", a.handleRemoveSantaMember)
			r.Put("/secret-santas/{id}/wishlist", a.handleSantaWishlist)
			r.Get("/secret-santas/{id}/friends", a.handleSantaFriends)
			r.Post("/secret-santas/{id}/invites", a.handleInviteToSanta)
			r.Post("/secret-santas/{id}/draw", a.handleDrawSanta)
			r.Delete("/secret-santas/{id}/draw", a.handleUndoSantaDraw)
			r.Post("/secret-santas/{id}/reveal", a.handleSantaReveal)
			r.Get("/secret-santas/{id}/ws", a.handleSantaSocket)
			r.Get("/secret-santas/{id}/media", a.handleSantaMedia)
			r.Post("/secret-santas/{id}/media", a.handleStartSantaUpload)
			r.Post("/secret-santas/{id}/media/{mediaId}/parts", a.handleSantaPartURLs)
			r.Put("/secret-santas/{id}/media/{mediaId}/preview", a.handleSantaPreview)
			r.Post("/secret-santas/{id}/media/{mediaId}/complete", a.handleCompleteSantaUpload)
			r.Delete("/secret-santas/{id}/media/{mediaId}", a.handleDeleteSantaMedia)
			r.Post("/secret-santa-invites/{id}/decline", a.handleDeclineSantaInvite)
			r.Post("/secret-santas/{id}/link", a.handleSantaLink)
			r.Post("/links/{token}/accept", a.handleAcceptInvite)

			r.Get("/retrospectives", a.handleListRetros)
			r.Post("/retrospectives", a.handleCreateRetro)
			r.Get("/retrospectives/{id}", a.handleGetRetro)
			r.Patch("/retrospectives/{id}", a.handleUpdateRetro)
			r.Delete("/retrospectives/{id}", a.handleDeleteRetro)
			r.Post("/retrospectives/{id}/join", a.handleJoinRetro)
			r.Post("/retrospectives/{id}/leave", a.handleLeaveRetro)
			r.Delete("/retrospectives/{id}/members/{userId}", a.handleRemoveRetroMember)
			r.Get("/retrospectives/{id}/friends", a.handleRetroFriends)
			r.Post("/retrospectives/{id}/invites", a.handleInviteToRetro)
			r.Post("/retrospectives/{id}/link", a.handleRetroLink)
			r.Post("/retrospectives/{id}/awards", a.handleAddRetroAward)
			r.Delete("/retrospectives/{id}/awards/{awardId}", a.handleDeleteRetroAward)
			r.Put("/retrospectives/{id}/awards/{awardId}/vote", a.handleRetroVote)
			r.Post("/retrospectives/{id}/close", a.handleCloseRetro)
			r.Delete("/retrospectives/{id}/close", a.handleReopenRetro)
			r.Post("/retrospectives/{id}/reveal", a.handleRetroReveal)
			r.Get("/retrospectives/{id}/ws", a.handleRetroSocket)
			r.Post("/retrospective-invites/{id}/decline", a.handleDeclineRetroInvite)

			r.Get("/rooms", a.handleListRooms)
			r.Post("/rooms", a.handleCreateRoom)
			r.Get("/rooms/{code}", a.handleGetRoom)
			r.Post("/rooms/{code}/join", a.handleJoinRoom)
			r.Post("/rooms/{code}/leave", a.handleLeaveRoom)
			r.Get("/rooms/{code}/ws", a.handleRoomSocket)
			r.Get("/rooms/{code}/friends", a.handleRoomFriends)
			r.Post("/rooms/{code}/invites", a.handleInviteToRoom)
			r.Post("/rooms/{code}/link", a.handleRoomLink)
			r.Put("/rooms/{code}/options", a.handleRoomOptions)
			r.Post("/rooms/{code}/start", a.handleStartMatch)
			r.Post("/rooms/{code}/action", a.handleMatchAction)
			r.Post("/rooms/{code}/stop", a.handleStopMatch)
			r.Post("/rooms/{code}/bots", a.handleAddBots)
			r.Delete("/rooms/{code}/bots", a.handleRemoveBots)
			r.Get("/rooms/{code}/messages", a.handleListMessages)
			r.Post("/rooms/{code}/messages", a.handleSendMessage)
			r.Get("/rooms/{code}/glance", a.handleGlance)
			r.Post("/rooms/{code}/activity", a.handleAddActivity)
			r.Delete("/rooms/{code}/activity", a.handleRemoveActivity)
		})
		r.NotFound(func(w http.ResponseWriter, r *http.Request) { writeError(w, 404, "Não encontrado.") })
	})

	if a.cfg.StaticDir != "" {
		r.Handle("/*", spaHandler(a.cfg.StaticDir))
	}
	return r
}

// spaHandler serves the built web app and falls back to index.html for client routes.
func spaHandler(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Clean("/" + r.URL.Path)
		if info, err := os.Stat(filepath.Join(dir, p)); err == nil && !info.IsDir() {
			if strings.HasPrefix(p, "/_app/immutable/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			files.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, filepath.Join(dir, "index.html"))
	})
}
