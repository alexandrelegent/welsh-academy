package middlewares

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/alegent/welsh-academy/constants"
	"gitlab.com/alegent/welsh-academy/users"
	"gitlab.com/alegent/welsh-academy/utils"
	"golang.org/x/exp/slices"
	"net/http"
)

func Role(itself bool, allowed ...users.Role) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authenticated := utils.ContextGet[users.User](ctx, constants.CtxUser)
		user := utils.ContextGet[users.User](ctx, constants.CtxUriBind)

		if itself && user.ID == authenticated.ID {
			return
		}

		if !slices.Contains(allowed, authenticated.Role) {
			utils.ContextAbortWithMistake(ctx, http.StatusForbidden)
			return
		}
	}
}
