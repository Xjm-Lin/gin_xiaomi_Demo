package models

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
)

type ginCookie struct{}

// 设置Cookie数据
func (cookie ginCookie) Set(c *gin.Context, key string, value interface{}) {
	bytes, _ := json.Marshal(value)

	//写入cookie的时候，使用des进行加密
	desKey := []byte("sfe023fa")            //解密解密使用的密钥，必须是8位
	encData, _ := DesEncrypt(bytes, desKey) //使用des进行加密

	//c.SetCookie(key, string(bytes), 3600*24*30, "/", c.Request.Host, false, true)
	c.SetCookie(key, string(encData), 3600*24*30, "/", "localhost", false, true)

}

// 获取Cookie数据
func (cookie ginCookie) Get(c *gin.Context, key string, obj interface{}) bool {
	valueStr, err1 := c.Cookie(key)
	if err1 == nil && valueStr != "" && valueStr != "[]" {
		//获取cookie的时候，对数据进行des解密
		desKey := []byte("sfe023fa") //解密解密使用的密钥，必须是8位
		decData, e := DesDecrypt([]byte(valueStr), desKey)
		if e != nil {
			return false
		} else {
			err2 := json.Unmarshal([]byte(decData), obj)
			return err2 == nil
		}
	}
	return false
}

// 删除Cookie数据，根据key重新设置cookie的value为空即可，时间改为-1
func (cookie ginCookie) Remove(c *gin.Context, key string) bool {
	c.SetCookie(key, "", -1, "/", "localhost", false, true)
	return true
}

var Cookie = &ginCookie{}
