package bootstrap

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	igo "github.com/rapide-go/inertia-go"
	"github.com/rapide-go/rapide"
	"github.com/rapide-go/rapide/auth"
	broadcast "github.com/rapide-go/rapide/broadcasting"
	"github.com/rapide-go/rapide/cache"
	schedule "github.com/rapide-go/rapide/console/scheduling"
	"github.com/rapide-go/rapide/database"
	"github.com/rapide-go/rapide/database/dialect"
	"github.com/rapide-go/rapide/database/schema"
	"github.com/rapide-go/rapide/http/health"
	"github.com/rapide-go/rapide/http/inertia"
	"github.com/rapide-go/rapide/http/middleware"
	"github.com/rapide-go/rapide/http/openapi"
	applog "github.com/rapide-go/rapide/log"
	"github.com/rapide-go/rapide/mail"
	"github.com/rapide-go/rapide/queue"
	"github.com/rapide-go/rapide/session"
	watch "github.com/rapide-go/watch"
	_ "modernc.org/sqlite"
	"starter/app/models"
	"starter/config"
	"starter/database/migrations"
	"starter/public"
	"starter/routes"
)

// NewApp explicitly wires all starter dependencies, runs migrations, and returns
// a ready-to-run *rapide.Server and *rapide.Router with zero global state.
func NewApp(ctx context.Context, cfg config.AppConfig) (*rapide.Server, *rapide.Router, error) {
	logger, logCloser, err := applog.New(cfg.Log, watch.LogHandler())
	if err != nil {
		return nil, nil, fmt.Errorf("init logger: %w", err)
	}

	if cfg.DB.Driver == "" || cfg.DB.Driver == "sqlite" {
		if cfg.DB.DSN != "" && cfg.DB.DSN != ":memory:" {
			_ = os.MkdirAll(filepath.Dir(cfg.DB.DSN), 0o755)
		}
	}

	db, err := database.Open(ctx, cfg.DB, database.WithQueryHook(watch.QueryHook()))
	if err != nil {
		if logCloser != nil {
			_ = logCloser.Close()
		}
		return nil, nil, fmt.Errorf("open db: %w", err)
	}

	if _, err := schema.NewMigrator(db.SQL(), migrations.All()...).Up(ctx); err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("run migrations: %w", err)
	}

	sessStore, err := session.NewSQLStore(db.SQL(), dialect.SQLite{})
	if err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("init session store: %w", err)
	}

	appCache := cache.New(cache.NewMemory())
	jobPool := queue.NewPool(4, 256)
	mailer := mail.LogDriver{Logger: logger}
	hub := broadcast.NewHub()

	inertiaCfg := igo.NewConfig()
	inertiaMiddleware := inertia.MiddlewareWith(inertiaCfg, func(r *http.Request, in *igo.Inertia) {
		if u, ok := auth.FromContext[models.User](r.Context()); ok {
			in.Share("auth", map[string]any{"user": u})
		} else if uid, ok := auth.SessionUserID(r.Context()); ok {
			if u, err := db.One[models.User](r.Context(), `SELECT id, name, email FROM users WHERE id = ? LIMIT 1`, uid); err == nil {
				in.Share("auth", map[string]any{"user": u})
			}
		}
	})

	r := rapide.NewRouter(rapide.WithRouterLogger(logger))
	r.Use(middleware.WebDefaults(logger,
		watch.Middleware(),
		session.MiddlewareWithStore(cfg.Session.Cookie, cfg.Session.Lifetime, sessStore),
		inertiaMiddleware,
	)...)

	if buildFS, err := fs.Sub(public.BuildFS, "build"); err == nil {
		r.Static("/build/", buildFS)
	}

	routes.Register(r, routes.Deps{
		DB:       db,
		Cache:    appCache,
		Queue:    jobPool,
		Mailer:   mailer,
		APIToken: cfg.APIToken,
	})

	sched := schedule.New(logger)
	sched.Call(func(sCtx context.Context) error {
		return sessStore.Sweep(sCtx, time.Now())
	}).EveryFiveMinutes().Name("session.sweep").WithoutOverlapping()

	r.Get("/up", health.Handler(health.DBCheck("sqlite", db.SQL()))).Name("health")
	openapi.Mount(r, "Rapide Starter API", "1.0.0")
	inertia.MountLive(r, hub, nil)
	watch.Mount(r, watch.WithScheduler(sched), watch.WithQueues("default"))

	srv := rapide.NewServer(cfg.Server, r,
		rapide.WithLogger(logger),
		rapide.WithBackground("queue", func(bgCtx context.Context) error {
			jobPool.Start(bgCtx)
			<-bgCtx.Done()
			return jobPool.Stop(context.Background())
		}),
		rapide.WithBackground("scheduler", sched.Run),
		rapide.WithCleanup("db", db.Close),
		rapide.WithCleanup("log", func() error {
			if logCloser != nil {
				return logCloser.Close()
			}
			return nil
		}),
	)

	logger.LogAttrs(ctx, slog.LevelInfo, "rapide app configured", slog.String("env", cfg.Env))
	return srv, r, nil
}
