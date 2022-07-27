package middlewares

import (
	"errors"
	"github.com/gin-gonic/gin"
	"gitlab.com/alegent/welsh-academy/constants"
	"gitlab.com/alegent/welsh-academy/utils"
	"gorm.io/gorm"
	"net/http"
)

func UriBind[T any](ctx *gin.Context) {
	db := *utils.ContextGet[*gorm.DB](ctx, constants.CtxDb)

	var bind T

	if err := ctx.ShouldBindUri(&bind); err != nil {
		utils.ContextAbortWithMistake(ctx, http.StatusNotFound)
		return
	}

	db = db.Where(bind).First(&bind)

	if errors.Is(db.Error, gorm.ErrRecordNotFound) {
		utils.ContextAbortWithMistake(ctx, http.StatusNotFound)
		return
	}

	if db.Error != nil {
		utils.ContextAbortWithError(ctx, db.Error)
		return
	}

	ctx.Set(constants.CtxUriBind, bind)
}
