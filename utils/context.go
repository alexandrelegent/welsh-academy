package utils

import (
	"github.com/gin-gonic/gin"
)

// ContextGetT
// Use generic to have a typed `ctx.Get` and avoid the cast dance everytime
func ContextGetT[T any, P *T](ctx *gin.Context, key string) P {
	element, exist := ctx.Get(key)

	if !exist {
		return nil
	}

	typed := element.(T)
	return &typed
}
