package admin

import (
	"encoding/json"
	"ginshop02/models"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MainController struct {
	BaseController
}

func (con MainController) Index(c *gin.Context) {

	//创建session
	session := sessions.Default(c)
	userinfo := session.Get("userinfo")
	//对获取到的数据进行类型断言
	userinfoStr, ok := userinfo.(string)

	if ok {
		//1、获取用户信息
		userinfoStruct := []models.Manager{}
		json.Unmarshal([]byte(userinfoStr), &userinfoStruct)

		//2、获取所有的权限
		accessList := []models.Access{}
		//使用自关联的方式查询顶级模块的下级模块
		//使用倒序的方式排序
		models.DB.Where("module_id=?", 0).Preload("AccessItem", func(db *gorm.DB) *gorm.DB {
			return db.Order("access.sort DESC")
		}).Order("sort DESC").Find(&accessList)
		//3、获取当前角色拥有的权限
		roleAccess := []models.RoleAccess{}
		models.DB.Where("role_id=?", userinfoStruct[0].RoleId).Find(&roleAccess)
		//4、循环将roleAccess结构体中的数据放到map中
		roleAccessMap := make(map[int]int)
		for _, v := range roleAccess {
			roleAccessMap[v.AccessId] = v.AccessId
		}
		//5、判断当前用户的角色下的权限在roleAccessMap中是否存在，如果存在，则将Checked字段更新为true
		for i := 0; i < len(accessList); i++ {
			if _, ok := roleAccessMap[accessList[i].Id]; ok {
				accessList[i].Checked = true
			}
			for j := 0; j < len(accessList[i].AccessItem); j++ {
				if _, ok := roleAccessMap[accessList[i].AccessItem[j].Id]; ok {
					accessList[i].AccessItem[j].Checked = true
				}
			}
		}
		//渲染到前台页面
		c.HTML(http.StatusOK, "admin/main/index.html", gin.H{
			"Username":   userinfoStruct[0].Username,     //登录用户的用户名
			"AccessList": accessList,                     //获取到的权限表
			"IsSuper":    userinfoStruct[0].IsSuper == 1, //是否为超级管理员
		})
	} else {
		//找不到session，则跳转到登录页面
		c.Redirect(302, "/admin/login")
	}

}
func (con MainController) Welcome(c *gin.Context) {
	c.HTML(http.StatusOK, "admin/main/welcome.html", gin.H{})
}

// 获取js传来的数据，然后再数据库中进行查询修改操作
func (con MainController) ChangeStatus(c *gin.Context) {

	id, err1 := models.Int(c.Query("id"))
	if err1 != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "传入的参数错误",
		})
		return
	}
	table := c.Query("table") //获取js传过来的数据库表名
	field := c.Query("field") //获取js传过来的数据库字段名
	//直接执行原生sql
	err2 := models.DB.Exec("update "+table+" set "+field+"=ABS("+field+"-1) where id=?", id).Error

	if err2 != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "修改失败，请重试",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "修改成功",
	})
}

// 使用ajax异步修改轮播图中的排序字段
func (con MainController) ChangeNum(c *gin.Context) {

	id, err1 := models.Int(c.Query("id"))
	if err1 != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "传入的参数错误",
		})
		return
	}
	table := c.Query("table") //获取js传过来的数据库表名
	field := c.Query("field") //获取js传过来的数据库字段名
	num := c.Query("num")
	//使用Exec执行原生SQL
	err2 := models.DB.Exec("update "+table+" set "+field+"="+num+" where id=?", id).Error
	if err2 != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "修改数据失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "修改成功",
	})
}

// 清除浏览器缓存
func (con MainController) FlushAll(c *gin.Context) {
	models.CacheDb.FlushAll()
	con.Success(c, "清除缓存成功", "/admin")
}
