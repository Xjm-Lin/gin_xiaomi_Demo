package itying

import (
	"fmt"
	"ginshop02/models"
	"net/http"
	"regexp"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type PassController struct {
	BaseController
}

// 用户登录
func (con PassController) Login(c *gin.Context) {

	prevPage := c.Request.Referer() //获取上一个页面的地址
	fmt.Println(prevPage)
	c.HTML(http.StatusOK, "itying/pass/login.html", gin.H{
		"prevPage": prevPage,
	})
}

// 获取图形验证码
func (con PassController) Captcha(c *gin.Context) {
	id, b64s, _, err := models.MakeCaptcha(50, 120, 2) //调用获取验证码的函数

	if err != nil {
		fmt.Println("error")
	}
	c.JSON(http.StatusOK, gin.H{
		"captchaId": id,
		"captImage": b64s,
	})
}

// 发送验证码
func (con PassController) SendCode(c *gin.Context) {
	//1、获取前台传输过来的数据
	phone := c.Query("phone")
	verifyCode := c.Query("verifyCode")
	captchaId := c.Query("captchaId")

	//如果captchaId等于resend的话，则表示第二次发送验证码，直接再session中进行验证
	if captchaId == "resend" {
		sessionDefault := sessions.Default(c)
		sessionVerifyCode := sessionDefault.Get("verifyCode")
		//使用session.Get("verifyCode")返回的是一个空接口类型，所以需要使用类型断言进行判断
		sessionVerifyCodeStr, ok := sessionVerifyCode.(string)

		//如果类型断言失败或者获取到的该用户的图形验证码和保存到session中的不一致，则跳转回到注册的第一步
		if !ok || verifyCode != sessionVerifyCodeStr {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "非法请求",
			})
			return
		}

	} else {
		//验证获取的验证码是否正确（不正确的话则返回相应的提醒）
		if flag := models.VerifyCaptcha(captchaId, verifyCode); !flag {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "验证码输入错误,请重试",
			})
			return
		}

		//将图形验证码保存到session中
		sessionDefault := sessions.Default(c)
		sessionDefault.Set("verifyCode", verifyCode)
		sessionDefault.Save()
	}

	//2、验证手机号是否合法
	pattern := `^[\d]{11}$`
	//使用正则表达式进行格式校验
	reg := regexp.MustCompile(pattern)
	if !reg.MatchString(phone) {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "手机号格式不合法，请重试",
		})
		return
	}

	//3、查看注册的手机号在数据库中是否存在
	userList := []models.User{}
	models.DB.Where("phone=?", phone).Find(&userList)
	if len(userList) > 1 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "该手机号已经注册,请直接登录",
		})
		return
	}

	//4、判断当前的IP地址发送的短信的次数
	currentDay := models.GetDay() //获取当前时间的日期，格式:年-月-日
	ip := c.ClientIP()            //获取当前的IP
	var sendCount int64           //统计短信发送的次数
	//在数据库中进行查找并且统计当天的这个IP发送短信的次数，防止短信轰炸
	models.DB.Table("user_temp").Where("ip=? AND add_time=?", ip, currentDay).Count(&sendCount)
	if sendCount > 10 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "该IP地址今天发送短信的次数已经达到上限,请明天再重试",
		})
		return
	}

	//5、验证当前手机号今天发送的次数是否合法
	userTemp := []models.UserTemp{}
	smsCode := models.GetRandomNum()       //获取随机数的验证码
	sign := models.Md5(phone + currentDay) //主要用于页面跳转，使用手机号+当天日期进行拼接加密保存
	models.DB.Where("phone=? AND add_day=?", phone, currentDay).Find(&userTemp)
	if len(userTemp) > 0 {
		//如果当前的手机号的发送次数已经超过3次的话，则进行对应的提醒
		if userTemp[0].SendCount > 2 {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "该手机号今天发送短信的次数已经达到上限,请明天再重试",
			})
			return
		} else {
			fmt.Println("第二次注册：自己继承验证码，这里只是作为测试")
			fmt.Println("测试的验证码为:", smsCode)
			//如果当前的手机号的发送次数没有超过3次话，则执行下面的代码
			session := sessions.Default(c)  //初始化sesion
			session.Set("smsCode", smsCode) //设置session
			session.Save()                  //保存session

			//更新数据库表中的数据
			oneUserTemp := models.UserTemp{}
			models.DB.Where("id=?", userTemp[0].Id).Find(&oneUserTemp)
			oneUserTemp.SendCount = oneUserTemp.SendCount + 1 //更新发送次数
			oneUserTemp.AddTime = int(models.GetUnix())       //更新添加时间
			models.DB.Save(&oneUserTemp)                      //将更新之后的数据保存到数据库中

			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"message": "短信发送成功",
				"sign":    sign,
			})
			return
		}

	} else {
		//1、生成短信验证码 发送验证码 调用短信发送的接口
		fmt.Println("第一次注册：自己继承验证码，这里只是作为测试")
		fmt.Println("测试的验证码为:", smsCode)

		//2、将验证码保存到服务器，保存到session中
		session := sessions.Default(c)  //初始化sesion
		session.Set("smsCode", smsCode) //设置session
		session.Save()                  //保存session
		//将数据保存到结构体中
		oneUserTemp := models.UserTemp{
			Ip:        ip,    //ip地址
			Phone:     phone, //手机号
			SendCount: 1,
			AddDay:    currentDay,            //获取当天的日期
			AddTime:   int(models.GetUnix()), //获取当前的时间戳
			Sign:      sign,                  //获取签名
		}
		models.DB.Create(&oneUserTemp) //将数据保存到数据库

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "短信发送成功",
			"sign":    sign,
		})
		return
	}
}

// 注册第二步验证发送验证码
func (con PassController) ValidateSmsCode(c *gin.Context) {
	//获取前端传过来的签名和验证码数据
	sign := c.Query("sign")
	smscode := c.Query("smscode")
	//1、验证数据是否合法
	userTemp := []models.UserTemp{}
	models.DB.Where("sign=?", sign).Find(&userTemp)
	if len(userTemp) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "非法请求",
		})
		return
	}

	//2、验证短信验证码是否正确
	sessionDefault := sessions.Default(c)
	sessionSmsCode := sessionDefault.Get("smsCode")
	sessionSmsCodeStr, ok := sessionSmsCode.(string)
	if !ok || smscode != sessionSmsCodeStr {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "短信验证码输入错误",
		})
		return
	}
	//3、判断验证码是否过期
	nowTime := models.GetUnix() //获取当前的时间，单位毫秒
	//用当前的时间-UserTemp表中用户添加的时间(除1000表示秒，除60表示分钟),如果大于15分钟，则提示验证码过期
	if (nowTime-int64(userTemp[0].AddTime))/1000/60 > 15 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "短信验证码已过期",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "短信验证码输入正确",
	})

}

// 用户注册第一步
func (con PassController) RegisterStep1(c *gin.Context) {
	c.HTML(http.StatusOK, "itying/pass/register_step1.html", gin.H{})
}

// 用户注册第二步
func (con PassController) RegisterStep2(c *gin.Context) {
	//获取前端js传过来的签名sigh和验证码verifyCode
	sign := c.Query("sign")
	verifyCode := c.Query("verifyCode")

	//用户注册的第二部，验证图形验证码和保存到session中的图形验证码是否一致
	session := sessions.Default(c)
	sessionVerifyCode := session.Get("verifyCode")
	//使用session.Get("verifyCode")返回的是一个空接口类型，所以需要使用类型断言进行判断
	sessionVerifyCodeStr, ok := sessionVerifyCode.(string)

	//如果类型断言失败或者获取到的该用户的图形验证码和保存到session中的不一致，则跳转回到注册的第一步
	if !ok || verifyCode != sessionVerifyCodeStr {
		c.Redirect(302, "/pass/registerStep1")
	}

	//fmt.Printf("获取到的sign为%v", sign)
	userTemp := []models.UserTemp{}
	models.DB.Where("sign=?", sign).Find(&userTemp)

	if len(userTemp) > 0 {
		//查找到数据，渲染页面数据
		c.HTML(http.StatusOK, "itying/pass/register_step2.html", gin.H{
			"phone":      userTemp[0].Phone,
			"sign":       sign,
			"verifyCode": verifyCode,
		})
	} else {
		//如果根据签名查找不到数据的话，则表示该用户不是通过正常渠道注册的，跳转回注册的第一步
		c.Redirect(302, "/pass/registerStep1")
	}

}

// 用户注册第三步
func (con PassController) RegisterStep3(c *gin.Context) {

	sign := c.Query("sign")
	smsCode := c.Query("smscode")
	//1、验证验证码是否合法
	session := sessions.Default(c)
	sessionSmsCode := session.Get("smsCode")
	sessionSmsCodeStr, ok := sessionSmsCode.(string)

	if !ok || smsCode != sessionSmsCodeStr {
		c.Redirect(302, "/pass/registerStep1")
		return
	}
	//2、验证签名是否合法
	userTemp := []models.UserTemp{}
	models.DB.Where("sign=?", sign).Find(&userTemp)
	fmt.Println("获取到的sign为", sign)
	if len(userTemp) > 0 {
		c.HTML(http.StatusOK, "itying/pass/register_step3.html", gin.H{
			"phone":   userTemp[0].Phone,
			"smsCode": smsCode,
			"sign":    sign,
		})
	} else {
		c.Redirect(302, "/pass/registerStep1")
		return
	}

}

// 处理注册第三步获取的表单数据
func (con PassController) DoRegister(c *gin.Context) {
	//1、获取表单数据
	sign := c.PostForm("sign")
	smsCode := c.PostForm("smsCode")
	password := c.PostForm("password")
	rpassword := c.PostForm("rpassword")

	//2、验证验证码是否合法
	session := sessions.Default(c)
	sessionSmsCode := session.Get("smsCode")
	sessionSmsCodeStr, ok := sessionSmsCode.(string)

	if !ok || smsCode != sessionSmsCodeStr {
		c.Redirect(302, "/")
		return
	}
	//3、验证密码是否合法
	if len(password) < 6 || password != rpassword {
		c.Redirect(302, "/")
		return
	}

	//4、验证签名是否合法
	userTemp := []models.UserTemp{}
	models.DB.Where("sign=?", sign).Find(&userTemp)
	if len(userTemp) > 0 {
		//5、完成注册
		user := models.User{
			Phone:    userTemp[0].Phone,     //手机号
			Password: models.Md5(password),  //密码，使用MD5加密保存
			LastIp:   c.ClientIP(),          //IP
			AddTime:  int(models.GetUnix()), //增加时间
			Status:   1,                     //状态
		}
		models.DB.Create(&user) //将数据写入到数据库

		//6、执行登录，将用户数据保存到cookie中
		models.Cookie.Set(c, "userinfo", user)

		c.Redirect(302, "/") //跳转到首页
	} else {
		c.Redirect(302, "/")
	}

}

// 处理用户首页的登录操作
func (con PassController) DoLogin(c *gin.Context) {
	//获取客户端传过来的数据
	phone := c.PostForm("phone")
	password := c.PostForm("password")
	captchaId := c.PostForm("captchaId")
	captchaVal := c.PostForm("captchaVal")

	//1、验证图形验证码是否正确
	if flag := models.VerifyCaptcha(captchaId, captchaVal); !flag {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "图形验证码不正确",
		})
		return
	}

	//2、验证用户名密码是否正确
	password = models.Md5(password) //对用户输入的密码进行MD5加密
	userList := []models.User{}
	models.DB.Where("phone=? AND password=?", phone, password).Find(&userList)
	if len(userList) > 0 {
		models.Cookie.Set(c, "userinfo", userList[0])
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "用户登录成功",
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "用户名或者密码输入错误",
		})
		return
	}

}

// 退出登录
func (con PassController) LoginOut(c *gin.Context) {
	//根据key删除cookie中的数据
	models.Cookie.Remove(c, "userinfo")

	prvepage := c.Request.Referer() //获取当前页面的上一个页面

	//如果获取到的上一个页面存在话，则跳转到上一个页面，否则跳转到首页
	if len(prvepage) > 0 {
		c.Redirect(302, prvepage)
	} else {
		c.Redirect(302, prvepage)
	}

}
