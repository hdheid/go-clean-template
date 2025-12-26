package middleware

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/middlewares/server/recovery"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/evrone/go-clean-template/pkg/logger"
)

func buildPanicMessage(ctx *app.RequestContext, err interface{}, stack []byte) string {
	var result strings.Builder

	result.WriteString(ctx.ClientIP())
	result.WriteString(" - ")
	result.WriteString(string(ctx.Method()))
	result.WriteString(" ")
	result.WriteString(ctx.Request.URI().String())
	result.WriteString(" PANIC DETECTED: ")
	result.WriteString(fmt.Sprintf("%v\n%s\n", err, string(stack)))

	return result.String()
}

// Recovery 中间件
func Recovery(l logger.Interface) app.HandlerFunc {
	return recovery.Recovery(recovery.WithRecoveryHandler(
		func(c context.Context, ctx *app.RequestContext, err interface{}, stack []byte) {
			// 1. 记录日志
			l.Error(buildPanicMessage(ctx, err, stack))

			// 2. 返回 500 错误
			ctx.AbortWithStatusJSON(consts.StatusInternalServerError, map[string]string{
				"error": "Internal Server Error",
			})
		},
	))
}
