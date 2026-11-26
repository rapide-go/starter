package controllers

import (
	igo "github.com/rapide-go/inertia-go"
	"github.com/rapide-go/rapide/auth"
	"github.com/rapide-go/rapide/database/query"
	"github.com/rapide-go/rapide/http/ctx"
	"github.com/rapide-go/rapide/http/inertia"
	"starter/app/models"
)

// Dashboard is the default DashboardController instance for route registration.
var Dashboard = &DashboardController{}

// DashboardController renders the authenticated overview with KPI stats,
// recent blog posts, and recent contact inquiries.
type DashboardController struct{}

func NewDashboardController() *DashboardController { return &DashboardController{} }

func (ctrl *DashboardController) Index(c *ctx.Ctx) error {
	user, err := auth.MustUser[models.User](c)
	if err != nil {
		return err
	}

	totalPosts, _ := query.Query[models.Post]().Count()
	myPosts, _ := query.Query[models.Post]().Where("user_id", user.ID).Count()
	totalContacts, _ := query.Query[models.Contact]().Count()

	recentPosts, err := query.Query[models.Post]().Latest().Limit(5).Get()
	if err != nil {
		return err
	}
	if recentPosts == nil {
		recentPosts = []models.Post{}
	}
	recentContacts, err := query.Query[models.Contact]().Latest().Limit(5).Get()
	if err != nil {
		return err
	}
	if recentContacts == nil {
		recentContacts = []models.Contact{}
	}

	return inertia.Render(c, "Dashboard", igo.Props{
		"totalPosts":    totalPosts,
		"myPosts":       myPosts,
		"totalContacts": totalContacts,
		"recentPosts":   recentPosts,
		"contacts":      recentContacts,
	})
}
