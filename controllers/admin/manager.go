package admin

import (
	"ginshop02/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type ManagerController struct {
	BaseController
}

// 管理员页面
func (con ManagerController) Index(c *gin.Context) {
	managerList := []models.Manager{}

	models.DB.Preload("Role").Find(&managerList)

	c.HTML(http.StatusOK, "admin/manager/index.html", gin.H{
		"managerList": managerList,
	})

}

func (con ManagerController) Add(c *gin.Context) {
	roleList := []models.Role{}
	models.DB.Find(&roleList)

	c.HTML(http.StatusOK, "admin/manager/add.html", gin.H{
		"roleList": roleList,
	})
}

// 执行管理员的添加操作
func (con ManagerController) DoAdd(c *gin.Context) {
	roleId, err1 := models.Int(c.PostForm("role_id"))
	if err1 != nil {
		con.Error(c, "传入的数据错误", "/admin/manager/add")
		return
	}
	//获取前端页面POST的数据
	username := strings.Trim(c.PostForm("username"), " ")
	password := strings.Trim(c.PostForm("password"), " ")
	mobile := strings.Trim(c.PostForm("mobile"), " ")
	email := strings.Trim(c.PostForm("email"), " ")

	//判断用户输入的用户名和密码是否合规
	if len(username) < 2 || len(password) < 6 {
		con.Error(c, "用户名或者密码不合规，请重新输入", "/admin/manager/add")
		return
	}

	//判断用户名是否存在
	managerList := []models.Manager{}
	models.DB.Where("username=?", username).Find(&managerList)
	if len(managerList) > 0 {
		con.Error(c, "用户名已经存在", "/admin/manager/add")
		return
	}

	//将获取到的前台页面的POST数据赋值到结构体中
	manager := models.Manager{
		Username: username,              //用户名
		Password: models.Md5(password),  //对密码进行加密
		Mobile:   mobile,                //手机号
		Email:    email,                 //邮箱
		RoleId:   roleId,                //管理员对应的角色
		AddTime:  int(models.GetUnix()), //当前的时间戳
		Status:   1,                     //用户状态
	}

	//将结构体中的数据写入到数据库，监听异常，如果异常则进行提示
	if err := models.DB.Save(&manager).Error; err != nil {
		con.Error(c, "数据写入失败", "/admin/manager/add")
	} else {
		con.Success(c, "数据写入成功", "/admin/manager")
	}
}

func (con ManagerController) Edit(c *gin.Context) {
	id, _ := models.Int(c.Query("id")) //获取页面传过来的id

	//根据id在数据库中进行查询
	manager := models.Manager{Id: id}
	models.DB.Find(&manager)

	//获取所有的角色
	roleList := []models.Role{}
	models.DB.Find(&roleList)

	//渲染前端页面
	c.HTML(http.StatusOK, "admin/manager/edit.html", gin.H{
		"manager":  manager,
		"roleList": roleList,
	})

}

// 执行修改操作
func (con ManagerController) DoEdit(c *gin.Context) {

	id, err1 := models.Int(c.PostForm("id"))
	if err1 != nil {
		con.Error(c, "传入的数据错误", "/admin/manager")
		return
	}
	roleId, err2 := models.Int(c.PostForm("role_id"))
	if err2 != nil {
		con.Error(c, "传入的数据错误", "/admin/manager")
		return
	}

	//获取前端页面POST的数据
	username := c.PostForm("username")
	password := c.PostForm("password")
	mobile := c.PostForm("mobile")
	email := c.PostForm("email")

	manager := models.Manager{Id: id} //根据id查找要修改的数据
	models.DB.Find(&manager)

	//将获取到的数据进行修改更新操作
	manager.Username = username
	manager.Mobile = mobile
	manager.Email = email
	manager.RoleId = roleId

	//判断密码是否为空，为空则表示不修改密码，为空表示修改密码

	if password != "" {
		if len(password) < 6 {
			con.Error(c, "密码长度不能小于6位", "/admin/manager/edit?id"+models.String(id))
			return
		}
		manager.Password = models.Md5(password)
	}

	err3 := models.DB.Save(&manager).Error //将结构体中的数据存储到数据库中
	if err3 != nil {
		con.Error(c, "修改数据失败", "/admin/manager/edit?id"+models.String(id))
		return
	}

	con.Success(c, "修改数据成功", "/admin/manager")

}

func (con ManagerController) Delete(c *gin.Context) {
	//删除管理员
	id, err := models.Int(c.Query("id"))
	if err != nil {
		con.Error(c, "传入的数据错误", "/admin/manager")
		return
	}
	manager := models.Manager{Id: id}
	models.DB.Delete(&manager)
	con.Success(c, "删除数据成功", "/admin/manager")

}
