package handler

import (
	"messaging-app/services/frontend/backend/middleware"

	"github.com/gin-gonic/gin"
)

type StaticHandler struct{ router *gin.Engine }

func NewStaticHandler(router *gin.Engine) *StaticHandler {
	return &StaticHandler{router: router}
}

func (s *StaticHandler) Routes(devMode bool) {
	var staticBasePath string
	if !devMode {
		staticBasePath = "/root/public"
	} else {
		staticBasePath = "./frontend/public"
	}

	static := s.router.Group("/", middleware.ServeGzippedFiles(!devMode))
	{
		static.GET("/static/js/*filepath", middleware.ServeStaticFiles("./frontend/src/js"))
		static.GET("/static/css/*filepath", middleware.ServeStaticFiles("./frontend/src/css"))
		static.GET("/static/public/*filepath", middleware.ServeStaticFiles(staticBasePath))
	}
}
