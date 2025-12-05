package middleware

import (
	"github.com/gin-gonic/gin"

	"git.hblab.vn/hblab/blockchain/base-api-go/pkg/apierrors"
	"git.hblab.vn/hblab/blockchain/base-api-go/pkg/response"
)

func HandleNoRoute(ctx *gin.Context) {
	err := apierrors.NewErrorf(apierrors.NotFound, "invalid url")
	response.Error(ctx, err)
}

func HandleNoMethod(ctx *gin.Context) {
	err := apierrors.NewErrorf(apierrors.NotFound, "invalid method")
	response.Error(ctx, err)
}

func HandleError(ctx *gin.Context) {
	ctx.Next()
	err := ctx.Errors.Last()
	if err == nil {
		return
	}
	response.Error(ctx, err)
}
