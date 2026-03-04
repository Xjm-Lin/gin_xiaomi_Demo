package models

import (
	"image/color"

	"github.com/mojocn/base64Captcha"
)

// 创建store，用自己自定义store的实现store的接口
// var store = base64Captcha.DefaultMemStore
var store base64Captcha.Store = RedisStore{}

// 获取验证码的函数
func MakeCaptcha(height int, width int, length int) (id, b64s, answer string, err error) {

	var driver base64Captcha.Driver

	//配置验证码的参数，高度、宽度、字体大小等等
	driverString := base64Captcha.DriverString{
		Height:          height,                                 //高度
		Width:           width,                                  //宽度
		NoiseCount:      0,                                      //干扰的程度
		ShowLineOptions: 2 | 4,                                  //干扰的线
		Length:          length,                                 //长度
		Source:          "1234567890qwertyuioplkjhgfdsazxcvbnm", //验证码来源
		//背景颜色
		BgColor: &color.RGBA{
			R: 3,
			G: 102,
			B: 214,
			A: 125,
		},
		Fonts: []string{"wqy-microhei.ttc"}, //字体
	}

	//将上面配置的driverString赋值给driver
	driver = driverString.ConvertFonts()

	//生成Captcha
	c := base64Captcha.NewCaptcha(driver, store)

	//根据Captcha生成验证码对应的id, b64s, answer, err
	id, b64s, answer, err = c.Generate()

	//将生成的信息进行返回
	return id, b64s, answer, err

}

//验证验证码

func VerifyCaptcha(id string, verifyValue string) bool {
	//fmt.Println(id, verifyValue)
	if store.Verify(id, verifyValue, true) {
		return true
	} else {
		return false
	}
}
