package middleware

import (
	"encoding/json"
	"fmt"
	"ginshop02/models"
	"os"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gopkg.in/ini.v1"
)

// 权限判断
func InitAdminAuthMiddleWare(c *gin.Context) {

	//进行权限控制，没有登录的用户不能进入用户管理中心

	//1、获取访问url地址
	//2、获取session内保存的用户信息
	//3、判断session中的信息是否存在，不存在的话跳转到登录界面
	//4、如果session不存在的话，判断当前访问的url是不是login,doLogin captcha,如果不是跳转到登录界面

	//1、获取访问url地址
	//因为请求地址后面有别的字符，所以根据?进行拆分，返回的是一个切片，所以需要[0]进行取值
	//c.Request.URL.String()获取当前请求地址的url，并转换成string类型
	pathName := strings.Split(c.Request.URL.String(), "?")[0]

	fmt.Println("请求的url地址为", pathName)
	//2、获取session内保存的用户信息
	session := sessions.Default(c)
	userinfo := session.Get("userinfo")

	//返回的userinfo是一个空接口，所以需要使用类型断言进行判断
	userinfoStr, ok := userinfo.(string)
	fmt.Println("请求的url是否存在", ok)
	if ok {
		//判断userinfo中用户是否存在
		var userinfoStruct []models.Manager
		err := json.Unmarshal([]byte(userinfoStr), &userinfoStruct) //将string类型的对象转换为结构体类型
		urlPath := strings.Replace(pathName, "/admin/", "", 1)
		//判断结构体中的用户是否存在,取反表示用户不存在，则继续跳转页面到登录界面
		if err != nil || !(len(userinfoStruct) > 0 && userinfoStruct[0].Username != "") {
			if pathName != "/admin/login" && pathName != "/admin/captcha" && pathName != "/admin/doLogin" {
				c.Redirect(302, "/admin/login")
			}
		} else {
			//如果该用户是超级管理员，则不进行权限的判断,IsSuper:1表示是超级管理员，0表示不是
			if userinfoStruct[0].IsSuper == 0 && !excludeAuthPath("/"+urlPath) {
				//用户成功登录之后，进行权限的判断

				//1、根据角色获取当前角色的权限列表，然后把权限id放进map中
				roleAccess := []models.RoleAccess{}
				models.DB.Where("role_id=?", userinfoStruct[0].RoleId).Find(&roleAccess)
				roleAccessMap := make(map[int]int)
				for _, v := range roleAccess {
					roleAccessMap[v.AccessId] = v.AccessId
				}

				//2、判断获取到的url在权限表中对应的id

				access := models.Access{}
				models.DB.Where("url=?", urlPath).Find(&access)

				//3、判断获取到的权限id在角色权限中间表中是否存在
				if _, ok := roleAccessMap[access.Id]; !ok {
					c.String(200, "没有权限访问")
					c.Abort() //终止访问
				}
			}

		}

	} else {
		//用户没有登录，直接进行跳转，排除login，captcha，doLogin的路由
		if pathName != "/admin/login" && pathName != "/admin/captcha" && pathName != "/admin/doLogin" {
			c.Redirect(302, "/admin/login")
		}

	}

}

// 排除权限判断
func excludeAuthPath(urlPath string) bool {
	//获取ini配置文件的内容
	config, iniErr := ini.Load("./conf/app.ini")
	if iniErr != nil {
		fmt.Printf("Fail to read file: %v", iniErr)
		os.Exit(1)
	}

	//获取配置文件中对应的字段值
	excludeAuthPath := config.Section("").Key("excludeAuthPath").String()
	//将获取到的字符串转换为切片
	excludeAuthPathSlice := strings.Split(excludeAuthPath, ",")

	//循环遍历切片对比数据，如果传入的url在配置文件中存在的话，则返回true
	for _, v := range excludeAuthPathSlice {
		if v == urlPath {
			return true
		}
	}
	return false
}
