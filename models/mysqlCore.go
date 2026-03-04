package models

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB
var err error

func init() {
	// 加载环境变量
	if err := LoadEnv(); err != nil {
		// 如果.env文件不存在，继续使用环境变量或默认值
		fmt.Println("Warning: .env file not found, using environment variables")
	}

	// 从环境变量获取数据库配置
	ip := GetEnv("MYSQL_HOST", "127.0.0.1")
	port := GetEnv("MYSQL_PORT", "3306")
	user := GetEnv("MYSQL_USER", "root")
	password := GetEnv("MYSQL_PASSWORD", "")
	database := GetEnv("MYSQL_DATABASE", "beego")

	dsn := fmt.Sprintf("%v:%v@tcp(%v:%v)/%v?charset=utf8mb4&parseTime=True&loc=Local", user, password, ip, port, database)

	// 参考 https://github.com/go-sql-driver/mysql#dsn-data-source-name 获取详情
	//dsn := "root:x1125135266@tcp(127.0.0.1:3306)/beego?charset=utf8mb4&parseTime=True&loc=Local"

	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		fmt.Println(err)
	}

}
