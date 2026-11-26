package migrations

import "github.com/rapide-go/rapide/database/schema"

func CreateContactsTable() schema.Migration {
	return schema.Migration{
		Name: "20260101000003_create_contacts_table",
		Up: func(s *schema.Builder) error {
			return s.Create("contacts", func(t *schema.Table) {
				t.ID()
				t.String("name")
				t.String("email")
				t.String("subject")
				t.Text("message")
				t.Timestamps()
			})
		},
		Down: func(s *schema.Builder) error {
			return s.Drop("contacts")
		},
	}
}
