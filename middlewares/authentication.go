package middlewares

import (
	"encoding/base64"
	"github.com/gin-gonic/gin"
	"gitlab.com/alegent/welsh-academy/constants"
	"gitlab.com/alegent/welsh-academy/mistake"
	"gitlab.com/alegent/welsh-academy/users"
	"gitlab.com/alegent/welsh-academy/utils"
	"gorm.io/gorm"
	"net/http"
	"strings"
)

// Authentication
// This is an authentication middleware that (really) quickly parse the authorization header,
// and try to find a user that have a corresponding username and hash password
//
// Note: I was wishing to use the `gin.BasicAuth` middleware instead, but it's seem too much basic (punch unintended)
// to handle properly a list of always growing, database saved, users.
// todo can probably be more concise
func Authentication(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authorization := ctx.GetHeader("authorization")

		if authorization == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, mistake.New(http.StatusUnauthorized))
			return
		}

		headerSplit := strings.Split(authorization, " ")

		if len(headerSplit) != 2 {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, mistake.New(http.StatusUnauthorized))
			return
		}

		authType := headerSplit[0]
		auth := headerSplit[1]

		if strings.ToLower(authType) != "basic" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, mistake.New(http.StatusUnauthorized))
			return
		}

		b, err := base64.StdEncoding.DecodeString(auth)

		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, mistake.New(http.StatusUnauthorized))
			return
		}

		split := strings.Split(string(b), ":")

		if len(split) != 2 {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, mistake.New(http.StatusUnauthorized))
			return
		}

		username := split[0]
		password := split[1]

		var user users.User

		db = db.Where(&users.User{
			Username: username,
			Password: utils.MultipassHash(users.HashSalt+password, users.HashPass),
		}).First(&user)

		if db.Error != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, mistake.New(http.StatusUnauthorized))
			return
		}

		ctx.Set(constants.CtxUser, user)
	}
}
