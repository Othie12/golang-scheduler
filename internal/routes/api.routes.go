package routes

import (
	"github.com/gin-gonic/gin"
	"scoul.com/scoul-scheduler/internal/handler"
)

func ApiRouter(mainRouter *gin.Engine) {
	apiRouter := mainRouter.Group("/api")
	smsHandler := handler.NewSMSHandler()

	apiRouter.POST("/send", smsHandler.SendSms)
}
