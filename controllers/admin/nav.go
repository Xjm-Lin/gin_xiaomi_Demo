package admin

import (
	"ginshop02/models"
	"math"
	"net/http"

	"github.com/gin-gonic/gin"
)

type NavController struct {
	BaseController
}

// 权限导航模块的所有权限
func (con NavController) Index(c *gin.Context) {

	page, _ := models.Int(c.Query("page"))
	if page == 0 {
		page = 1
	}
	//每页显示的数据数量
	pageSize := 5

	navList := []models.Nav{}                                              //创建Nav结构体的切片
	models.DB.Offset((page - 1) * pageSize).Limit(pageSize).Find(&navList) //在数据库中进行查找

	//获取数据的总页数，用于分页显示数据
	var count int64
	models.DB.Table("nav").Count(&count)

	//返回到前台页面
	c.HTML(http.StatusOK, "admin/nav/index.html", gin.H{
		"navList":    navList,
		"totalPages": math.Ceil(float64(count) / float64(pageSize)), //根据获取的总数量计算显示的页数
		"page":       page,
	})
}

func (con NavController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "admin/nav/add.html", gin.H{})
}

// 执行添加导航权限
func (con NavController) DoAdd(c *gin.Context) {
	//获取前端表单数据
	title := c.PostForm("title")
	link := c.PostForm("link")
	position, _ := models.Int(c.PostForm("position"))
	isOpennew, _ := models.Int(c.PostForm("is_opennew"))
	relation := c.PostForm("relation")
	sort, _ := models.Int(c.PostForm("sort"))
	status, _ := models.Int(c.PostForm("status"))
	if title == "" {
		con.Error(c, "标题不能为空", "/admin/nav/add")
		return
	}
	//将数据同步到结构体中
	nav := models.Nav{
		Title:     title,
		Link:      link,
		Position:  position,
		IsOpennew: isOpennew,
		Relation:  relation,
		Sort:      sort,
		Status:    status,
		AddTime:   int(models.GetUnix()),
	}
	//保存结构体中的数据到数据库
	err := models.DB.Create(&nav).Error
	if err != nil {
		con.Error(c, "新增导航数据失败", "/admin/nav/add")
		return
	} else {
		con.Success(c, "新增导航数据成功", "/admin/nav")

	}
}

func (con NavController) Edit(c *gin.Context) {
	id, err := models.Int(c.Query("id")) //获取url中的id

	if err != nil {
		con.Error(c, "传入的数据错误", "/admin/nav")
		return
	} else {
		nav := models.Nav{Id: id}
		models.DB.Find(&nav)

		//把数据传到前端
		c.HTML(http.StatusOK, "admin/nav/edit.html", gin.H{
			"nav": nav,
		})
	}

}
func (con NavController) DoEdit(c *gin.Context) {
	//执行修改导航
	id, err := models.Int(c.PostForm("id"))
	if err != nil {
		con.Error(c, "传入的数据错误", "/admin/nav")
		return
	}

	//获取前端数据
	title := c.PostForm("title")
	link := c.PostForm("link")
	position, _ := models.Int(c.PostForm("position"))
	isOpennew, _ := models.Int(c.PostForm("is_opennew"))
	relation := c.PostForm("relation")
	sort, _ := models.Int(c.PostForm("sort"))
	status, _ := models.Int(c.PostForm("status"))
	if title == "" {
		con.Error(c, "标题不能为空", "/admin/nav/add")
		return
	}

	//修改数据
	nav := models.Nav{Id: id}
	models.DB.Find(&nav)
	nav.Title = title
	nav.Link = link
	nav.Position = position
	nav.IsOpennew = isOpennew
	nav.Relation = relation
	nav.Sort = sort
	nav.Status = status

	if err := models.DB.Save(&nav).Error; err != nil {
		con.Error(c, "修改失败", "/admin/nav/edit?id="+models.String(id))
		return
	} else {
		con.Success(c, "修改成功", "/admin/nav/edit?id="+models.String(id))
	}

}

func (con NavController) Delete(c *gin.Context) {
	//执行删除角色
	id, err := models.Int(c.Query("id"))
	if err != nil {
		con.Error(c, "传入数据错误", "/admin/nav")
		return
	}
	nav := models.Nav{Id: id}
	if err := models.DB.Delete(&nav).Error; err != nil {
		con.Error(c, "删除数据失败", "/admin/nav")
		return
	} else {
		con.Success(c, "删除数据成功", "/admin/nav")
	}

}

// 传输授权相关的数据
func (con NavController) Auth(c *gin.Context) {
	//1、获取url传过来的id
	roleId, err := models.Int(c.Query("id"))
	if err != nil {
		con.Error(c, "传入的数据错误", "/admin/nav")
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

	c.HTML(http.StatusOK, "admin/nav/auth.html", gin.H{
		"roleId":     roleId,
		"accessList": accessList,
	})

}

// 执行授权的操作
func (con NavController) DoAuth(c *gin.Context) {
	//获取前端页面的单个表单的数据
	roleId, err := models.Int(c.PostForm("role_id"))
	if err != nil {
		con.Error(c, "传入的数据错误", "/admin/nav")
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

	con.Success(c, "修改权限成功", "/admin/nav")

}
