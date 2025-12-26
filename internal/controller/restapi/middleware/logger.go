package middleware

import (
	"context"
	"strconv"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/evrone/go-clean-template/pkg/logger"
)

func buildRequestMessage(ctx *app.RequestContext) string {
	var result strings.Builder

	result.WriteString(ctx.ClientIP())
	result.WriteString(" - ")
	result.WriteString(string(ctx.Method()))
	result.WriteString(" ")
	result.WriteString(ctx.Request.URI().String())
	result.WriteString(" - ")
	result.WriteString(strconv.Itoa(ctx.Response.StatusCode()))
	result.WriteString(" ")
	result.WriteString(strconv.Itoa(len(ctx.Response.Body())))

	return result.String()
}

func Logger(l logger.Interface) app.HandlerFunc {
	return func(c context.Context, ctx *app.RequestContext) {
		// 1. 执行后续的处理链 (类似于 Fiber 的 ctx.Next())
		// 注意：Hertz 的 Next 不需要接收返回值
		ctx.Next(c)

		// 2. 业务处理完后，记录日志
		// 注意：buildRequestMessage 也需要修改参数类型
		l.Info(buildRequestMessage(ctx))
	}
}
