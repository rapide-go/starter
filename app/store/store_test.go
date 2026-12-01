package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/rapide-go/rapide/database"
	"github.com/rapide-go/rapide/database/schema"
	_ "modernc.org/sqlite"
	"starter/app/store"
	"starter/database/migrations"
)

func TestSQLCStoreWithRapideDBAndQueryHook(t *testing.T) {
	t.Parallel()

	var hooked int
	db, err := database.Open(t.Context(), database.Config{
		Driver: "sqlite",
		DSN:    ":memory:",
	}, database.WithQueryHook(func(_ context.Context, _ string, _ time.Duration, _ error) {
		hooked++
	}))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if _, err := schema.NewMigrator(db.SQL(), migrations.All()...).Up(t.Context()); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// *database.DB satisfies store.DBTX directly, so sqlc queries trigger Rapide's QueryHook!
	queries := store.New(db)
	now := time.Now().UTC()

	u, err := queries.CreateUser(t.Context(), store.CreateUserParams{
		Name:         "Ada Lovelace",
		Email:        "ada@rapide.dev",
		PasswordHash: "hashed",
		CreatedAt:    now,
		UpdatedAt:    now,
	})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	_, err = queries.CreatePost(t.Context(), store.CreatePostParams{
		UserID:    u.ID,
		Title:     "Hello sqlc",
		Slug:      "hello-sqlc",
		Body:      "Type-safe SQL with Rapide DB.",
		Published: true,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}

	posts, err := queries.ListPublishedPosts(t.Context())
	if err != nil || len(posts) != 1 || posts[0].Slug != "hello-sqlc" {
		t.Fatalf("unexpected ListPublishedPosts: %+v (err=%v)", posts, err)
	}

	if hooked != 3 {
		t.Fatalf("expected 3 sqlc queries to trigger QueryHook, got %d", hooked)
	}
}
