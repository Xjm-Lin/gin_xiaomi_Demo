package itying

import (
	"ginshop02/models"

	"github.com/gin-gonic/gin"
)

type AddressController struct {
	BaseController
}

// 新增收货地址
func (con AddressController) AddAddress(c *gin.Context) {
	//1、获取用户信息以及表单提交的数据
	user := models.User{}
	models.Cookie.Get(c, "userinfo", &user)

	//获取前端post的数据
	name := c.PostForm("name")
	phone := c.PostForm("phone")
	address := c.PostForm("address")

	//2、判断收货地址的数量
	var addressNum int64
	models.DB.Table("address").Where("uid=?", user.Id).Count(&addressNum)
	if addressNum > 10 {
		c.JSON(200, gin.H{
			"success": false,
			"message": "收货地址的数量已经超过了限制，请编辑以前的收货地址",
		})
	}

	//3、更新用户的收货地址的默认收货地址状态为0
	models.DB.Table("address").Where("uid=?", user.Id).Updates(map[string]interface{}{"default_address": 0})

	//4、增加当前的收货地址，让默认的收货地址的状态为1
	addressResult := models.Address{
		Uid:            user.Id,
		Name:           name,
		Phone:          phone,
		Address:        address,
		DefaultAddress: 1,
	}
	models.DB.Create(&addressResult)

	//5、返回当前用户所有的收货地址
	addressList := []models.Address{}
	models.DB.Where("uid=?", user.Id).Order("id desc").Find(&addressList)

	c.JSON(200, gin.H{
		"success": true,
		"message": "地址写入成功",
		"result":  addressList,
	})
}

// 根据id获取收货地址
func (con AddressController) GetOneAddressList(c *gin.Context) {
	addressId, err := models.Int(c.Query("addressId"))
	if err != nil {
		c.JSON(200, gin.H{
			"success": false,
			"message": "传入的参数错误1",
		})
		return
	}
	//查询用户信息
	user := models.User{}
	models.Cookie.Get(c, "userinfo", &user)

	//根据传入的地址ID和用户ID查询address表的数据
	addressList := []models.Address{}
	models.DB.Where("id=? AND uid=?", addressId, user.Id).Find(&addressList)
	if len(addressList) > 0 {
		c.JSON(200, gin.H{
			"success": true,
			"result":  addressList[0],
			"message": "修改数据成功",
		})
	} else {
		c.JSON(200, gin.H{
			"success": false,
			"message": "传入的参数错误2",
		})
	}
}

// 修改收货地址
func (con AddressController) EditAddress(c *gin.Context) {
	//1、获取用户信息以及表单提交的数据
	user := models.User{}
	models.Cookie.Get(c, "userinfo", &user)

	//获取前端post的数据
	id, err := models.Int(c.PostForm("id"))
	name := c.PostForm("name")
	phone := c.PostForm("phone")
	address := c.PostForm("address")

	if err != nil {
		c.JSON(200, gin.H{
			"success": false,
			"message": "传入参数错误",
		})
		return
	}

	//2、更新用户的收货地址的默认收货地址状态为0
	models.DB.Table("address").Where("uid=?", user.Id).Updates(map[string]interface{}{"default_address": 0})

	//3、修改数据库地址表中的数据
	editAddress := models.Address{Id: id}
	models.DB.Find(&editAddress)
	editAddress.Name = name
	editAddress.Phone = phone
	editAddress.Address = address
	editAddress.DefaultAddress = 1
	models.DB.Save(&editAddress)

	//4、返回当前用户所有的收货地址
	addressList := []models.Address{}
	models.DB.Where("uid=?", user.Id).Order("id desc").Find(&addressList)

	if len(addressList) > 0 {
		c.JSON(200, gin.H{
			"success": true,
			"result":  addressList,
			"message": "修改数据成功",
		})
	} else {
		c.JSON(200, gin.H{
			"success": false,
			"message": "传入的参数错误",
		})
	}

}

// 修改默认的收货地址
func (con AddressController) ChangeDefaultAddress(c *gin.Context) {
	//1、获取用户信息以及表单提交的数据
	user := models.User{}
	models.Cookie.Get(c, "userinfo", &user)

	addressId, err := models.Int(c.Query("addressId"))
	if err != nil {
		c.JSON(200, gin.H{
			"success": false,
			"message": "传入参数错误",
		})
		return
	}

	//2、将当前用户下面的所有收获地址的状态改为0
	models.DB.Table("address").Where("uid=?", user.Id).Updates(map[string]interface{}{"default_address": 0})

	//3、根据前台传过来的地址id查找对应的地址，把默认状态改为1
	models.DB.Table("address").Where("uid=? AND id=?", user.Id, addressId).Updates(map[string]interface{}{"default_address": 1})

	c.JSON(200, gin.H{
		"success": true,
		"message": "收货地址更新成功",
	})
}
