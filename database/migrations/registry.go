package migrations

import "github.com/rapide-go/rapide/database/schema"

// All returns the ordered list of migrations for the starter application.
func All() []schema.Migration {
	return []schema.Migration{
		CreateUsersTable(),
		CreatePostsTable(),
		CreateContactsTable(),
	}
}
