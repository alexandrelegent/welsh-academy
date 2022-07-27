package configurations

import (
	"gitlab.com/alegent/welsh-academy/constants"
	"gitlab.com/alegent/welsh-academy/middlewares"
	"net/http"

	"github.com/gin-gonic/gin"
	"gitlab.com/alegent/welsh-academy/users"
	"gorm.io/gorm"
)

func WelshServer(db *gorm.DB) *gin.Engine {
	server := gin.Default()

	server.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "UP"})
	})

	dbGroup := server.Group("", func(ctx *gin.Context) {
		ctx.Set(constants.CtxDb, db)
	})

	authGroup := dbGroup.Group("", middlewares.AuthMiddleware(db))
	authGroup.POST("/users", middlewares.RoleMiddleware(false, users.Admin), users.NewUser)
	authGroup.GET("/users/:id", middlewares.RoleMiddleware(true, users.Admin), users.GetUser)
	authGroup.PUT("/users/:id", middlewares.RoleMiddleware(true, users.Admin), users.UpdateUser)
	authGroup.DELETE("/users/:id", middlewares.RoleMiddleware(true, users.Admin), users.DeleteUser)
	return server
}
