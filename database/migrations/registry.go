package migrations

import (
	"github.com/rapide-go/rapide"
	"github.com/rapide-go/rapide/database/schema"
)

func init() {
	rapide.RegisterMigrations(All()...)
}

// All returns the ordered list of migrations executed by `go run . migrate` and auto-boot.
func All() []schema.Migration {
	return []schema.Migration{
		CreateUsersTable(),
		CreatePostsTable(),
		CreateContactsTable(),
	}
}
