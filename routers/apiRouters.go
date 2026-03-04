package routers

import (
	"ginshop02/controllers/api"

	"github.com/gin-gonic/gin"
)

func ApiRouters(r *gin.Engine) {
	//V1 的路由分组
	apiV1Routers := r.Group("/api/v1")
	{
		apiV1Routers.GET("/", api.V1Controller{}.Index)
		apiV1Routers.GET("/navlist", api.V1Controller{}.NavList)
		apiV1Routers.POST("/doLogin", api.V1Controller{}.DoLogin)
	}

	//V2 的路由分组
	apiV2Routers := r.Group("/api/v2")
	{
		apiV2Routers.GET("/", api.V2Controller{}.Index)
		apiV2Routers.GET("/userlist", api.V2Controller{}.UserList)
		apiV2Routers.GET("/plist", api.V2Controller{}.PList)
	}
}
