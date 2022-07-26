package configurations

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gitlab.com/alegent/welsh-academy/users"
	"gorm.io/gorm"
)

const CTX_DB = "db"

func WelshServer(db *gorm.DB) *gin.Engine {
	server := gin.Default()

	server.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status": "UP",
		})
	})

    dbGroup := server.Group("", func (ctx *gin.Context) {
        ctx.Set(CTX_DB, db)
    })

	dbGroup.POST("/users", users.NewUser)
	return server

}
