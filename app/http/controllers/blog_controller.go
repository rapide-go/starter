package controllers

import (
	"fmt"
	"strings"
	"time"

	igo "github.com/rapide-go/inertia-go"
	"github.com/rapide-go/rapide/auth"
	"github.com/rapide-go/rapide/auth/gate"
	"github.com/rapide-go/rapide/cache"
	"github.com/rapide-go/rapide/database/query"
	"github.com/rapide-go/rapide/http/ctx"
	"github.com/rapide-go/rapide/http/inertia"
	"github.com/rapide-go/rapide/support/str"
	"starter/app/models"
)

// Blog is the default BlogController instance for route registration.
var Blog = &BlogController{}

// BlogController handles SQLite-backed blog pages rendered with Inertia + Svelte 5.
type BlogController struct{}

func NewBlogController() *BlogController { return &BlogController{} }

func (ctrl *BlogController) Index(c *ctx.Ctx) error {
	posts, err := cache.RememberCoalesced("blog:posts:index", 30*time.Second, func() ([]models.Post, error) {
		return query.Query[models.Post]().Latest().Get()
	})
	if err != nil {
		return err
	}
	if posts == nil {
		posts = []models.Post{}
	}
	return inertia.Render(c, "Blog/Index", igo.Props{
		"posts": posts,
	})
}

func (ctrl *BlogController) Show(c *ctx.Ctx) error {
	post, err := query.Query[models.Post]().Where("slug", c.Param("slug")).FirstOrFail()
	if err != nil {
		return err
	}

	authorName := "Unknown Author"
	if author, err := post.Author().First(); err == nil {
		authorName = author.Name
	}

	u, ok := auth.User[models.User](c)
	canDelete := ok && gate.Allows(u, "delete-post", post)
	return inertia.Render(c, "Blog/Show", igo.Props{
		"post":       post,
		"authorName": authorName,
		"canDelete":  canDelete,
	})
}

func (ctrl *BlogController) Create(c *ctx.Ctx) error {
	return inertia.Render(c, "Blog/Create", igo.Props{})
}

func (ctrl *BlogController) Store(c *ctx.Ctx) error {
	user, err := auth.MustUser[models.User](c)
	if err != nil {
		return err
	}

	var in struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	readInput(c, &in)
	title := strings.TrimSpace(in.Title)
	body := strings.TrimSpace(in.Body)
	if len(title) < 3 || len(body) < 10 {
		return inertia.BackWithErrors(c, map[string]string{
			"general": "Title (3+ chars) and body (10+ chars) are required.",
		})
	}

	slug := str.Slug(title)
	if slug == "" {
		slug = "post"
	}
	post, err := query.Query[models.Post]().Create(models.Post{
		UserID:    user.ID,
		Title:     title,
		Slug:      fmt.Sprintf("%s-%d", slug, time.Now().Unix()%10000),
		Body:      body,
		Published: true,
	})
	if err != nil {
		return err
	}

	cache.Forget("blog:posts:index")
	inertia.FlashSession(c, "status", "Published \""+post.Title+"\"!")
	return inertia.Redirect(c, "/posts/"+post.Slug)
}

func (ctrl *BlogController) Destroy(c *ctx.Ctx) error {
	user, err := auth.MustUser[models.User](c)
	if err != nil {
		return err
	}
	id, err := c.ParamInt("id")
	if err != nil {
		return err
	}
	post, err := query.Query[models.Post]().FindOrFail(id)
	if err != nil {
		return err
	}
	if err := gate.Authorize(user, "delete-post", post); err != nil {
		return err
	}
	if _, err := query.Query[models.Post]().Where("id", post.ID).Delete(); err != nil {
		return err
	}
	cache.Forget("blog:posts:index")
	inertia.FlashSession(c, "status", "Post deleted.")
	return inertia.Redirect(c, "/")
}
