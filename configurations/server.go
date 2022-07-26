package configurations

import (
	"gitlab.com/alegent/welsh-academy/middlewares"
	"net/http"

	"github.com/gin-gonic/gin"
	"gitlab.com/alegent/welsh-academy/users"
	"gorm.io/gorm"
)

const CtxDb = "db"

func WelshServer(db *gorm.DB) *gin.Engine {
	server := gin.Default()

	server.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status": "UP",
		})
	})

	dbGroup := server.Group("", func(ctx *gin.Context) {
		ctx.Set(CtxDb, db)
	})

	authGroup := dbGroup.Group("", middlewares.AuthMiddleware(db))
	authGroup.POST("/users", users.NewUser)
	return server
}
