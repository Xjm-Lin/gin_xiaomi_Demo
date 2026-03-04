package admin

import (
	"ginshop02/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type RoleController struct {
	BaseController
}

// 权限角色管理
func (con RoleController) Index(c *gin.Context) {
	roleList := []models.Role{} //创建Role结构体的切片
	models.DB.Find(&roleList)   //在数据库中进行查找
	//返回到前台页面
	c.HTML(http.StatusOK, "admin/role/index.html", gin.H{
		"roleList": roleList,
	})
}

func (con RoleController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "admin/role/add.html", gin.H{})
}

// 执行添加角色
func (con RoleController) DoAdd(c *gin.Context) {
	//获取前端页面的数据，Trim是去除空格
	title := strings.Trim(c.PostForm("title"), " ")
	description := strings.Trim(c.PostForm("description"), " ")

	if title == "" {
		con.Error(c, "标题不能为空", "/admin/role/add")
		return
	}
	//获得role对应的结构体并进行赋值
	role := models.Role{
		Title:       title,                 //标题
		Description: description,           //描述
		Status:      1,                     //状态
		AddTime:     int(models.GetUnix()), //添加时间
	}

	//写入到数据库中
	err := models.DB.Create(&role).Error
	if err != nil {
		con.Error(c, "增加角色失败", "/admin/role/add")
		return
	} else {
		con.Success(c, "增加角色成功", "/admin/role")
	}

}

func (con RoleController) Edit(c *gin.Context) {
	id, err := models.Int(c.Query("id")) //获取url中的id
	//方法1:
	//role := models.Role{}                   //实例化结构体对象
	//models.DB.Where("id=?", id).Find(&role) //根据获取到的id在数据库中查找对应的数据并赋值给结构体
	//方法2:
	if err != nil {
		con.Error(c, "传入的数据错误", "/admin/role")
		return
	} else {
		role := models.Role{Id: id}
		models.DB.Find(&role)

		//把数据传到前端
		c.HTML(http.StatusOK, "admin/role/edit.html", gin.H{
			"role": role,
		})
	}

}
func (con RoleController) DoEdit(c *gin.Context) {
	//执行修改角色
	id, err := models.Int(c.PostForm("id"))
	if err != nil {
		con.Error(c, "传入的数据错误", "/admin/role")
		return
	}
	//通过PostFor获取前端页面POST的数据
	title := strings.Trim(c.PostForm("title"), " ")
	description := strings.Trim(c.PostForm("description"), " ")

	if title == "" {
		con.Error(c, "标题不能为空", "/admin/role/edit")
		return
	}

	role := models.Role{Id: id} //查找对应id的数据并放在role结构体中
	models.DB.Find(&role)
	role.Title = title             //直接对对应的值进行修改
	role.Description = description //直接对对应的值进行修改

	if err := models.DB.Save(&role).Error; err != nil {
		con.Error(c, "修改失败", "/admin/role/edit?id="+models.String(id))
		return
	} else {
		con.Success(c, "修改成功", "/admin/role/edit?id="+models.String(id))
	}

}

func (con RoleController) Delete(c *gin.Context) {
	//执行删除角色
	c.HTML(http.StatusOK, "admin/role/index.html", gin.H{})
	id, err := models.Int(c.Query("id"))
	if err != nil {
		con.Error(c, "传入数据错误", "/admin/role")
		return
	}
	role := models.Role{Id: id}
	if err := models.DB.Delete(&role).Error; err != nil {
		con.Error(c, "删除数据失败", "/admin/role")
		return
	} else {
		con.Success(c, "删除数据成功", "/admin/role")
	}

}

// 传输授权相关的数据
func (con RoleController) Auth(c *gin.Context) {
	//1、获取url传过来的id
	roleId, err := models.Int(c.Query("id"))
	if err != nil {
		con.Error(c, "传入的数据错误", "/admin/role")
		return
	}
	//2、获取所有角色的权限
	accessList := []models.Access{}
	models.DB.Where("module_id=?", 0).Preload("AccessItem").Find(&accessList)

	//3、获取当前id下有哪些权限
	roldAccess := []models.RoleAccess{}
	models.DB.Where("role_id=?", roleId).Find(&roldAccess)
	//创建一个map类型的对象用于存储获取到的角色的权限
	roleAccessMap := make(map[int]int)
	//循环将获取到的结构体中的数据放入map类型的对象中
	for _, v := range roldAccess {
		roleAccessMap[v.AccessId] = v.AccessId
	}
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

	c.HTML(http.StatusOK, "admin/role/auth.html", gin.H{
		"roleId":     roleId,
		"accessList": accessList,
	})

}

// 执行授权的操作
func (con RoleController) DoAuth(c *gin.Context) {
	//获取前端页面的单个表单的数据
	roleId, err := models.Int(c.PostForm("role_id"))
	if err != nil {
		con.Error(c, "传入的数据错误", "/admin/role")
		return
	}
	//获取前端页面的数组数据
	accessIds := c.PostFormArray("access_node[]")

	//删除当前角色对应的所有权限，不然会存在重复添加的问题
	roleAccess := models.RoleAccess{}
	models.DB.Where("role_id=?", roleId).Delete(&roleAccess)

	//循环将获取到的角色ID和权限ID保存到中间表中role_access中
	for _, v := range accessIds {
		roldAccess := models.RoleAccess{} //实例化结构体
		roldAccess.RoleId = roleId        //角色ID
		accessId, _ := models.Int(v)      //类型转换
		roldAccess.AccessId = accessId    //权限ID
		models.DB.Create(&roldAccess)     //将结构体中的数据保存到数据库中
	}

	con.Success(c, "修改权限成功", "/admin/role")

}
