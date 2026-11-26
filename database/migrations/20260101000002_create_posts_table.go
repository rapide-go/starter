package migrations

import "github.com/rapide-go/rapide/database/schema"

func CreatePostsTable() schema.Migration {
	return schema.Migration{
		Name: "20260101000002_create_posts_table",
		Up: func(s *schema.Builder) error {
			if err := s.Create("posts", func(t *schema.Table) {
				t.ID()
				t.ForeignID("user_id")
				t.String("title")
				t.String("slug").Unique()
				t.Text("body")
				t.Boolean("published").Default("1")
				t.SoftDeletes()
				t.Timestamps()
			}); err != nil {
				return err
			}
			return s.AddIndex("posts", "idx_posts_user_id", false, "user_id")
		},
		Down: func(s *schema.Builder) error {
			return s.Drop("posts")
		},
	}
}
