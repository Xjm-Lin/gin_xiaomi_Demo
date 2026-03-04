package routers

import (
	"ginshop02/controllers/admin"
	"ginshop02/middleware"

	"github.com/gin-gonic/gin"
)

func AdminRouters(r *gin.Engine) {

	//admin的路由分组
	adminRouters := r.Group("/admin", middleware.InitAdminAuthMiddleWare)
	{

		//后台管理系统的路由
		adminRouters.GET("/", admin.MainController{}.Index)
		adminRouters.GET("/welcome", admin.MainController{}.Welcome)

		//前端ajax使用的修改轮播图状态的路由
		adminRouters.GET("/changeStatus", admin.MainController{}.ChangeStatus)
		//前端ajax使用的修改轮播图排序的路由
		adminRouters.GET("/changeNum", admin.MainController{}.ChangeNum)

		//清除缓存的路由(清除redis缓存)
		adminRouters.GET("/flushAll", admin.MainController{}.FlushAll)

		//登录界面的路由
		adminRouters.GET("/login", admin.LoginController{}.Index)
		adminRouters.GET("/captcha", admin.LoginController{}.Captcha)
		adminRouters.POST("/doLogin", admin.LoginController{}.DoLogin)
		adminRouters.GET("/loginout", admin.LoginController{}.LoginOut) //退出登录

		////轮流播放图片增删改查的路由
		adminRouters.GET("/focus", admin.FocusController{}.Index)
		adminRouters.GET("/focus/add", admin.FocusController{}.Add)
		adminRouters.POST("/focus/doAdd", admin.FocusController{}.DoAdd)
		adminRouters.GET("/focus/edit", admin.FocusController{}.Edit)
		adminRouters.POST("/focus/doEdit", admin.FocusController{}.DoEdit)
		adminRouters.GET("/focus/delete", admin.FocusController{}.Delete)

		//管理员管理增删改查的路由
		adminRouters.GET("/manager", admin.ManagerController{}.Index)
		adminRouters.GET("/manager/add", admin.ManagerController{}.Add)
		adminRouters.POST("/manager/doAdd", admin.ManagerController{}.DoAdd)
		adminRouters.GET("/manager/edit", admin.ManagerController{}.Edit)
		adminRouters.POST("/manager/doEdit", admin.ManagerController{}.DoEdit)
		adminRouters.GET("/manager/delete", admin.ManagerController{}.Delete)

		//用户角色管理增删改查的路由
		adminRouters.GET("/role", admin.RoleController{}.Index)
		adminRouters.GET("/role/add", admin.RoleController{}.Add)
		adminRouters.POST("/role/doAdd", admin.RoleController{}.DoAdd)
		adminRouters.GET("/role/edit", admin.RoleController{}.Edit)
		adminRouters.POST("/role/doEdit", admin.RoleController{}.DoEdit)
		adminRouters.GET("/role/delete", admin.RoleController{}.Delete)
		//角色授权相关操作的路由
		adminRouters.GET("/role/auth", admin.RoleController{}.Auth)
		adminRouters.POST("/role/doAuth", admin.RoleController{}.DoAuth)

		//用户导航管理增删改查的路由
		adminRouters.GET("/nav", admin.NavController{}.Index)
		adminRouters.GET("/nav/add", admin.NavController{}.Add)
		adminRouters.POST("/nav/doAdd", admin.NavController{}.DoAdd)
		adminRouters.GET("/nav/edit", admin.NavController{}.Edit)
		adminRouters.POST("/nav/doEdit", admin.NavController{}.DoEdit)
		adminRouters.GET("/nav/delete", admin.NavController{}.Delete)

		////权限列表管理增删改查的路由
		adminRouters.GET("/access", admin.AccessController{}.Index)
		adminRouters.GET("/access/add", admin.AccessController{}.Add)
		adminRouters.POST("/access/doAdd", admin.AccessController{}.DoAdd)
		adminRouters.GET("/access/edit", admin.AccessController{}.Edit)
		adminRouters.POST("/access/doEdit", admin.AccessController{}.DoEdit)
		adminRouters.GET("/access/delete", admin.AccessController{}.Delete)

		//商品分类管理增删改查的路由
		adminRouters.GET("/goodsCate", admin.GoodsCateController{}.Index)
		adminRouters.GET("/goodsCate/add", admin.GoodsCateController{}.Add)
		adminRouters.POST("/goodsCate/doAdd", admin.GoodsCateController{}.DoAdd)
		adminRouters.GET("/goodsCate/edit", admin.GoodsCateController{}.Edit)
		adminRouters.POST("/goodsCate/doEdit", admin.GoodsCateController{}.DoEdit)
		adminRouters.GET("/goodsCate/delete", admin.GoodsCateController{}.Delete)

		//商品类型增删改查的路由
		adminRouters.GET("/goodsType", admin.GoodsTypeController{}.Index)
		adminRouters.GET("/goodsType/add", admin.GoodsTypeController{}.Add)
		adminRouters.POST("/goodsType/doAdd", admin.GoodsTypeController{}.DoAdd)
		adminRouters.GET("/goodsType/edit", admin.GoodsTypeController{}.Edit)
		adminRouters.POST("/goodsType/doEdit", admin.GoodsTypeController{}.DoEdit)
		adminRouters.GET("/goodsType/delete", admin.GoodsTypeController{}.Delete)

		//商品类型属性的相关路由
		adminRouters.GET("/goodsTypeAttribute", admin.GoodsTypeAttributeController{}.Index)
		adminRouters.GET("/goodsTypeAttribute/add", admin.GoodsTypeAttributeController{}.Add)
		adminRouters.POST("/goodsTypeAttribute/doAdd", admin.GoodsTypeAttributeController{}.DoAdd)
		adminRouters.GET("/goodsTypeAttribute/edit", admin.GoodsTypeAttributeController{}.Edit)
		adminRouters.POST("/goodsTypeAttribute/doEdit", admin.GoodsTypeAttributeController{}.DoEdit)
		adminRouters.GET("/goodsTypeAttribute/delete", admin.GoodsTypeAttributeController{}.Delete)

		//商品的相关路由
		adminRouters.GET("/goods", admin.GoodsController{}.Index)
		adminRouters.GET("/goods/add", admin.GoodsController{}.Add)
		adminRouters.POST("/goods/doAdd", admin.GoodsController{}.DoAdd)
		adminRouters.GET("/goods/edit", admin.GoodsController{}.Edit)
		adminRouters.POST("/goods/doEdit", admin.GoodsController{}.DoEdit)
		adminRouters.GET("/goods/delete", admin.GoodsController{}.Delete)
		//根据商品类型id获取对应的商品属性
		adminRouters.GET("/goods/goodsTypeAttribute", admin.GoodsController{}.GoodsTypeAttribute)

		//获取富文本编辑器图片的路由
		adminRouters.POST("/goods/editorImageUpload", admin.GoodsController{}.EditorImageUpload)
		adminRouters.POST("/goods/goodsImageUpload", admin.GoodsController{}.GoodsImageUpload)

		//处理前端ajax请求修改图片颜色的路由
		adminRouters.GET("/goods/changeGoodsImageColor", admin.GoodsController{}.ChangeGoodsImageColor)

		//处理前端ajax请求删除图片的路由
		adminRouters.GET("/goods/removeGoodsImage", admin.GoodsController{}.RemoveGoodsImage)

		//处理系统设置的路由
		adminRouters.GET("/setting", admin.SettingController{}.Index)
		adminRouters.POST("/setting/doEdit", admin.SettingController{}.DoEdit)
	}

}
