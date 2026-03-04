package main

import (
	"ginshop02/models"
	"ginshop02/routers"
	"text/template"

	"github.com/gin-contrib/cors"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {
	//创建路由引擎
	//r := gin.Default()
	r := gin.New()
	//设置cors为允许跨域
	r.Use(cors.Default())

	//自定义模板函数
	r.SetFuncMap(template.FuncMap{
		"UnixToTime": models.UnixToTime, //获取时间戳
		"Str2Html":   models.Str2Html,   //将字符串转换为HTML
		"FormatImag": models.FormatImag, //判断图片的存储在本地还是OSS服务器
		"Sub":        models.Sub,        //用户计算前端页面显示的切片长度
		"Mul":        models.Mul,        //前端使用计算价格的模板函数
		"SubStr":     models.SubStr,     //截取字符串的方法
		"FormatAttr": models.FormatAttr, //将markdown代码解析为HTML的函数
	})

	//创建HTML加载模板
	r.LoadHTMLGlob("templates/**/**/*")

	//创建静态web目录
	r.Static("/static", "./static")

	//配置cookie的存储引擎，从环境变量读取加密密钥
	cookieSecret := models.GetEnv("COOKIE_SECRET", "secret111")
	store := cookie.NewStore([]byte(cookieSecret))

	//配置session的存储引擎,store是前面创建的存储引擎，也可以替换成其他的存储引擎
	r.Use(sessions.Sessions("mysession", store))

	//default路由分组
	routers.DefaultRouters(r)
	//admin路由分组
	routers.AdminRouters(r)
	//api路由分组
	routers.ApiRouters(r)

	//指定访问8080端口，指定之后，输入网站地址的时候就不用在localhost后面加上8080端口
	//r.Run(":80")
	r.Run()
}
