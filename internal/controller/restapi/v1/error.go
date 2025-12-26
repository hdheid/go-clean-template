package v1

import (
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/evrone/go-clean-template/internal/controller/restapi/v1/response"
)

func errorResponse(ctx *app.RequestContext, code int, msg string) {
	ctx.AbortWithStatusJSON(code, response.Error{Error: msg})
}
