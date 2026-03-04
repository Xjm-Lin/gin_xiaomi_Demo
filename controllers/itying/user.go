package itying

import (
	"ginshop02/models"
	"math"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	BaseController
}

func (con UserController) Index(c *gin.Context) {
	// c.String(http.StatusOK, "首页")
	var tpl = "itying/user/welcome.html"
	con.Render(c, tpl, gin.H{})
}

// 获取当前用户下面的所有的订单商品信息
func (con UserController) OrderList(c *gin.Context) {

	//0、实现数据分页
	page, _ := models.Int(c.Query("page"))
	if page == 0 {
		page = 1
	}
	pageSize := 2

	//1、获取当前用户信息
	user := models.User{}
	models.Cookie.Get(c, "userinfo", &user)

	//设置数据库的查询条件
	where := "uid=" + models.String(user.Id)

	//0、实现用户订单信息的模糊查询
	//获取模糊查询的关键词
	keywords := c.Query("keywords")
	if keywords != "" {
		orderItemList := []models.OrderItem{}
		models.DB.Where("product_title like ?", "%"+keywords+"%").Find(&orderItemList)

		var str string
		for i := 0; i < len(orderItemList); i++ {
			if i == 0 {
				str += models.String(orderItemList[i].OrderId)
			} else {
				str += "," + models.String(orderItemList[i].OrderId)
			}

		}
		where += " AND id in (" + str + ")" //拼接数据库查询的sql语句
	}

	//按照状态来筛选商品信息
	orderStatus, statusErr := models.Int(c.Query("order_status"))
	if statusErr == nil && orderStatus >= 0 {
		where += " AND order_status=" + models.String(orderStatus)
	} else {
		orderStatus = -1
	}

	//2、获取用户下面的所有订单信息并且使用关联查询的方式获取订单内的商品信息
	orderList := []models.Order{}
	models.DB.Where(where).Offset((page - 1) * pageSize).Limit(pageSize).Preload("OrderItem").Order("add_time desc").Find(&orderList)

	//fmt.Printf("获取到的用户商品数据为#%v", orderList)
	//获取订单信息的总数量，用于前端的分页显示
	var count int64
	models.DB.Where(where).Table("order").Count(&count)

	//3、渲染数据
	var tpl = "itying/user/order.html"
	con.Render(c, tpl, gin.H{
		"orderList":   orderList,
		"page":        page,                                          //当前分页数，用于数据分页显示
		"keywords":    keywords,                                      //用于分页的模糊查询url传值
		"orderStatus": orderStatus,                                   //用于根据状态查询商品数据的url拼接
		"totalPages":  math.Ceil(float64(count) / float64(pageSize)), //用于分页显示，每页显示的商品总数量

	})
}

// 处理订单详情页面
func (con UserController) OrderInfo(c *gin.Context) {
	//获取传过来的订单ID
	id, err := models.Int(c.Query("id"))
	if err != nil {
		c.Redirect(302, "/user/order")
	}
	//查询用户的信息
	user := models.User{}
	models.Cookie.Get(c, "userinfo", &user)

	//根据订单ID查询订单信息
	order := []models.Order{}
	models.DB.Where("id=? AND uid=?", id, user.Id).Preload("OrderItem").Find(&order)

	if len(order) == 0 {
		c.Redirect(302, "/user/order")
		return
	}

	var tpl = "itying/user/order_info.html"
	con.Render(c, tpl, gin.H{
		"order": order[0],
	})
}
