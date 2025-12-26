package v1

import (
	"github.com/cloudwego/hertz/pkg/route"
	"github.com/evrone/go-clean-template/internal/usecase"
	"github.com/evrone/go-clean-template/pkg/logger"
	"github.com/go-playground/validator/v10"
)

// NewTranslationRoutes -.
func NewTranslationRoutes(apiV1Group *route.RouterGroup, t usecase.Translation, l logger.Interface) {
	r := &V1{t: t, l: l, v: validator.New()}

	translationGroup := apiV1Group.Group("/translation")

	{
		translationGroup.GET("/history", r.history)
		translationGroup.POST("/do-translate", r.doTranslate)
	}
}
