package middleware

import (
	"ginshop02/models"

	"github.com/gin-gonic/gin"
)

func InitUserAuthMiddleWare(c *gin.Context) {

	//使用中间件判断用户是否登录
	user := models.User{}
	isLogin := models.Cookie.Get(c, "userinfo", &user)

	//判断如果在cookie中获取不到数据的话，则跳转回到登录界面
	if !isLogin || len(user.Phone) != 11 {
		c.Redirect(302, "/pass/login")
		return
	}
}
