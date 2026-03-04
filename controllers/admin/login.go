package admin

import (
	"encoding/json"
	"fmt"
	"ginshop02/models"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type LoginController struct {
	BaseController
}

// 默认的登录首页
func (con LoginController) Index(c *gin.Context) {

	c.HTML(http.StatusOK, "admin/login/index.html", gin.H{
		"dosubmit": "提交",
	})
}

func (con LoginController) DoLogin(c *gin.Context) {

	//获取前台的验证码进行验证处理
	verifyValue := c.PostForm("verifyValue")
	captchaId := c.PostForm("captchaId")

	//获取前端传过来的数据
	username := c.PostForm("username") //用户名
	password := c.PostForm("password") //密码

	fmt.Println("获取到的账号密码为", username, password)
	//验证获取到的验证码
	err := models.VerifyCaptcha(captchaId, verifyValue)

	if err {
		//验证码验证成功之后，判断用户名密码在数据库中是否存在DoLogin
		userInfoList := []models.Manager{}
		password = models.Md5(password) //对密码进行加密
		//在数据库中进行查找
		models.DB.Where("username=? and password=?", username, password).Find(&userInfoList)

		if len(userInfoList) > 0 {

			//使用json.Marshal将获取到的结构体的切片转换为json类型的数据，返回的是[]byte
			userinfoSlince, _ := json.Marshal(userInfoList)

			session := sessions.Default(c)                  //创建session的
			session.Set("userinfo", string(userinfoSlince)) //设置session，将[]byte转换成string
			session.Save()                                  //保存session

			con.Success(c, "登录成功", "/admin")
		} else {
			con.Error(c, "用户名或者密码错误", "/admin/login")
		}

		//验证成功之后跳转后台管理页面
		//con.success(c, "验证成功", "/admin")
	} else {
		//验证失败跳转到登录界面
		con.Error(c, "验证失败", "/admin/login")
	}

}

// 获取验证码
func (con LoginController) Captcha(c *gin.Context) {
	id, b64s, _, err := models.MakeCaptcha(40, 100, 2) //调用获取验证码的函数
	if err != nil {
		fmt.Println("error")
	}

	c.JSON(http.StatusOK, gin.H{
		"captchaId": id,
		"captImage": b64s,
	})
}

// 退出登录
func (con LoginController) LoginOut(c *gin.Context) {
	session := sessions.Default(c)
	session.Delete("userinfo")
	session.Save()

	con.Success(c, "退出成功", "/admin/login")
}
