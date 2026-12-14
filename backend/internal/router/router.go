package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	"github.com/qamqor/backend/internal/auth"
	"github.com/qamqor/backend/internal/config"
	"github.com/qamqor/backend/internal/handlers"
	"github.com/qamqor/backend/internal/middleware"
	"github.com/qamqor/backend/internal/models"
	"github.com/qamqor/backend/internal/repository"
	"github.com/qamqor/backend/internal/service"
)

type Dependencies struct {
	DB     *sqlx.DB
	Config *config.Config
	TM     *auth.TokenManager

	Users    *repository.UsersRepo
	Auth     *service.AuthService
	Cases    *service.CaseService
	Docs     *service.DocumentService
	Messages *service.MessageService
	Tasks    *service.TaskService
	Admin    *service.AdminService
	Articles *service.ArticleService
}

func New(d Dependencies) *gin.Engine {
	r := gin.New()
	r.Use(middleware.RequestID(), middleware.Recovery(), middleware.StructuredLogger(), middleware.CORS(d.Config.CORS))

	r.GET("/healthz", handlers.Health(d.DB))

	authH := handlers.NewAuthHandler(d.Auth, d.Users)
	casesH := handlers.NewCasesHandler(d.Cases, d.Users)
	docsH := handlers.NewDocumentsHandler(d.Docs, d.Cases, d.Users)
	msgH := handlers.NewMessagesHandler(d.Messages, d.Cases, d.Users)
	taskH := handlers.NewTasksHandler(d.Tasks, d.Cases, d.Users)
	adminH := handlers.NewAdminHandler(d.Admin)
	articlesH := handlers.NewArticlesHandler(d.Articles, d.Users)

	api := r.Group("/api/v1")
	{

		authGroup := api.Group("/auth")
		authGroup.POST("/register", authH.Register)
		authGroup.POST("/login", authH.Login)
		authGroup.POST("/refresh", authH.Refresh)
		authGroup.POST("/logout", authH.Logout)

		api.GET("/categories", casesH.Categories)

		protected := api.Group("")
		protected.Use(middleware.RequireAuth(d.TM))
		{
			protected.GET("/me", authH.Me)
			protected.GET("/messages/unread-count", msgH.UnreadCount)
			protected.GET("/messages/inbox", msgH.Inbox)

			articles := protected.Group("/articles")
			{
				articles.GET("", articlesH.List)
				articles.GET("/:id", articlesH.Get)
			}

			cases := protected.Group("/cases")
			{
				cases.POST("", casesH.Create)
				cases.GET("", casesH.List)
				cases.GET("/:id", casesH.Get)
				cases.DELETE("/:id", casesH.Delete)
				cases.PATCH("/:id/status", casesH.SetStatus)
				cases.POST("/:id/submit", casesH.Submit)
				cases.POST("/:id/claim", middleware.RequireRole(models.RoleLawyer), casesH.Claim)

				cases.GET("/:id/intake", casesH.GetIntake)
				cases.POST("/:id/intake/answer", casesH.AnswerIntake)

				cases.GET("/:id/timeline", casesH.Timeline)
				cases.GET("/:id/gaps", casesH.Gaps)

				cases.POST("/:id/documents", docsH.Upload)
				cases.GET("/:id/documents", docsH.ListForCase)

				cases.POST("/:id/messages", msgH.Send)
				cases.GET("/:id/messages", msgH.List)
				cases.GET("/:id/messages/unread-count", msgH.UnreadCountForCase)

				cases.POST("/:id/tasks", taskH.Create)
				cases.GET("/:id/tasks", taskH.ListForCase)
			}

			documents := protected.Group("/documents")
			{
				documents.GET("/:docId/download", docsH.Download)
				documents.DELETE("/:docId", docsH.Delete)
			}

			tasks := protected.Group("/tasks")
			{
				tasks.PATCH("/:taskId/status", taskH.SetStatus)
				tasks.DELETE("/:taskId", taskH.Delete)
			}

			admin := protected.Group("/admin")
			admin.Use(middleware.RequireRole(models.RoleAdmin))
			{
				admin.GET("/users", adminH.ListUsers)
				admin.PATCH("/users/:id/active", adminH.SetUserActive)
				admin.PATCH("/users/:id/role", adminH.SetUserRole)
				admin.GET("/stats", adminH.Stats)
				admin.GET("/audit-log", adminH.AuditLog)

				admin.POST("/articles", articlesH.Create)
				admin.PATCH("/articles/:id", articlesH.Update)
				admin.DELETE("/articles/:id", articlesH.Delete)
			}
		}
	}

	return r
}
