package migrations

import "github.com/rapide-go/rapide/database/schema"

func CreateUsersTable() schema.Migration {
	return schema.Migration{
		Name: "20260101000001_create_users_table",
		Up: func(s *schema.Builder) error {
			return s.Create("users", func(t *schema.Table) {
				t.ID()
				t.String("name")
				t.String("email").Unique()
				t.String("role").Default("'member'")
				t.String("password_hash")
				t.SoftDeletes()
				t.Timestamps()
			})
		},
		Down: func(s *schema.Builder) error {
			return s.Drop("users")
		},
	}
}
