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
		// todo i'm pretty that is not right ... it should be residing beside a mutex or an arc of some sort ...
		ctx.Set(CtxDb, db)
	})

	authGroup := dbGroup.Group("", middlewares.AuthMiddleware(db))
	authGroup.POST("/users", middlewares.RoleMiddleware(false, users.Admin), users.NewUser)
	return server
}
