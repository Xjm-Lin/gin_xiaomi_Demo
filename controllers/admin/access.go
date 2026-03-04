package admin

import (
	"ginshop02/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AccessController struct {
	BaseController
}

// 权限列表显示
func (con AccessController) Index(c *gin.Context) {

	accessList := []models.Access{}
	models.DB.Where("module_id=?", 0).Preload("AccessItem").Find(&accessList)

	c.HTML(http.StatusOK, "admin/access/index.html", gin.H{
		"accessList": accessList,
	})

}

// 添加权限的页面
func (con AccessController) Add(c *gin.Context) {
	//查找出顶级模块的值，渲染到前端页面
	accessList := []models.Access{}
	models.DB.Where("module_id=?", 0).Find(&accessList)

	c.HTML(http.StatusOK, "admin/access/add.html", gin.H{
		"accessList": accessList,
	})
}

// 执行添加权限的操作
func (con AccessController) DoAdd(c *gin.Context) {

	//获取前台页面的表单数据
	moduleName := c.PostForm("module_name")
	accessType, err1 := models.Int(c.PostForm("type"))
	actionName := c.PostForm("action_name")
	url := c.PostForm("url")
	moduleId, err2 := models.Int(c.PostForm("module_id"))
	sort, err3 := models.Int(c.PostForm("sort"))
	description := c.PostForm("description")
	status, err4 := models.Int(c.PostForm("status"))

	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		con.Error(c, "传入数据错误", "/admin/access/add")
		return
	}
	//对结构体中的数据进行赋值操作
	access := models.Access{
		ModuleName:  moduleName,
		ActionName:  actionName,
		Type:        accessType,
		Url:         url,
		ModuleId:    moduleId,
		Sort:        sort,
		Description: description,
		Status:      status,
		AddTime:     int(models.GetUnix()),
	}

	//保存到数据库中
	err5 := models.DB.Create(&access).Error
	if err5 != nil {
		con.Error(c, "新增数据失败", "/admin/access/add")
		return
	}
	con.Success(c, "新增数据成功", "/admin/access")

	//c.HTML(http.StatusOK, "admin/access/add.html", gin.H{})
}

// 添加修改权限的页面
func (con AccessController) Edit(c *gin.Context) {
	//根据传过来的id在数据库中获取对应的数据
	id, err1 := models.Int(c.Query("id"))
	if err1 != nil {
		con.Error(c, "获取数据错误", "/admin/access")
		return
	}
	access := models.Access{Id: id}
	models.DB.Find(&access)

	//查找出顶级模块的值，渲染到前端页面
	accessList := []models.Access{}
	models.DB.Where("module_id=?", 0).Find(&accessList)

	c.HTML(http.StatusOK, "admin/access/edit.html", gin.H{
		"accessList": accessList,
		"access":     access,
	})
}

// 处理修改权限的操作
func (con AccessController) DoEdit(c *gin.Context) {
	//获取前台页面的表单数据
	id, err1 := models.Int(c.PostForm("id"))
	moduleName := c.PostForm("module_name")
	accessType, err2 := models.Int(c.PostForm("type"))
	actionName := c.PostForm("action_name")
	url := c.PostForm("url")
	moduleId, err3 := models.Int(c.PostForm("module_id"))
	sort, err4 := models.Int(c.PostForm("sort"))
	description := c.PostForm("description")
	status, err5 := models.Int(c.PostForm("status"))

	if err1 != nil || err2 != nil || err3 != nil || err4 != nil || err5 != nil {
		con.Error(c, "传入数据错误", "/admin/access/add")
		return
	}
	if moduleName == "" {
		con.Error(c, "模块名称不能为空", "/admin/access/add?id="+models.String(id))
		return
	}
	//将查找到的数据进行覆盖修改
	access := models.Access{Id: id}
	models.DB.Find(&access)
	//将对应的字段进行修改
	access.ModuleName = moduleName
	access.Type = accessType
	access.ActionName = actionName
	access.Url = url
	access.ModuleId = moduleId
	access.Sort = sort
	access.Description = description
	access.Status = status

	//将结构体数据同步到数据库
	if err := models.DB.Save(&access).Error; err != nil {
		con.Error(c, "数据修改失败", "/admin/access/edit")
		return
	}
	con.Success(c, "数据修改成功", "/admin/access")

}

// 处理删除权限的操作
func (con AccessController) Delete(c *gin.Context) {
	id, err1 := models.Int(c.Query("id"))
	if err1 != nil {
		con.Error(c, "传入的数据有误", "/admin/access")
		return
	}
	access := models.Access{Id: id}
	models.DB.Find(&access)
	//表示这是一个顶级的模板
	if access.ModuleId == 0 {
		accessList := []models.Access{}
		//判断这个模块下面还有没有其他的模块，如果有的话，则不能进行删除操作
		models.DB.Where("module_id=?", access.Id).Find(&accessList)
		if len(accessList) > 0 {
			con.Error(c, "当前模块下面还有子模块，请删除干净再来删除这个模块", "/admin/access")
			return
		} else {
			//如果下面没有子模块，则可以进行删除操作
			models.DB.Delete(&access)
			con.Success(c, "删除成功", "/admin/access")
		}
	} else {
		models.DB.Delete(&access)
		con.Success(c, "删除成功", "/admin/access")
	}

}
