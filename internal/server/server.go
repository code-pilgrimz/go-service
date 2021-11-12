package server

import (
	"github.com/gin-gonic/gin"

	user "github.com/code-pilgrimz/go-service/internal/user"
	organization "github.com/code-pilgrimz/go-service/internal/organization"
	project "github.com/code-pilgrimz/go-service/internal/project"
	task "github.com/code-pilgrimz/go-service/internal/task"
	comment "github.com/code-pilgrimz/go-service/internal/comment"
	tag "github.com/code-pilgrimz/go-service/internal/tag"
	invoice "github.com/code-pilgrimz/go-service/internal/invoice"
	payment "github.com/code-pilgrimz/go-service/internal/payment"
	notification "github.com/code-pilgrimz/go-service/internal/notification"
	webhook "github.com/code-pilgrimz/go-service/internal/webhook"
	api_key "github.com/code-pilgrimz/go-service/internal/api_key"
	audit_log "github.com/code-pilgrimz/go-service/internal/audit_log"
)

func New() *gin.Engine {
	r := gin.Default()
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	api := r.Group("/api")
	user.NewHandler().Register(api)
	organization.NewHandler().Register(api)
	project.NewHandler().Register(api)
	task.NewHandler().Register(api)
	comment.NewHandler().Register(api)
	tag.NewHandler().Register(api)
	invoice.NewHandler().Register(api)
	payment.NewHandler().Register(api)
	notification.NewHandler().Register(api)
	webhook.NewHandler().Register(api)
	api_key.NewHandler().Register(api)
	audit_log.NewHandler().Register(api)
	return r
}
