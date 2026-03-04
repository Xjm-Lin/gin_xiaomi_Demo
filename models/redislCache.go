package models

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"gopkg.in/ini.v1"
)

var ctx = context.Background()
var rdbClient *redis.Client
var redisEnable bool

// 初始化项目的时候自动执行该函数连接Redis
func init() {

	//读取./conf/app.ini文件中的redis数据库信息
	config, err := ini.Load("./conf/app.ini")
	//监听异常
	if err != nil {
		fmt.Printf("Fail to read file: %v", err)
		os.Exit(1)
	}

	ip := config.Section("redis").Key("ip").String()                   //获取./conf/app.ini文件下的ip
	port := config.Section("redis").Key("port").String()               //获取./conf/app.ini文件下的port
	redisEnable, _ = config.Section("redis").Key("redisEnable").Bool() //获取./conf/app.ini文件下的redisEnable

	//如果redisEnable为true的，才连接redis缓存
	if redisEnable {
		//连接Redis数据库
		rdbClient = redis.NewClient(&redis.Options{
			Addr:     ip + ":" + port, //连接的地址:IP地址:端口号
			Password: "",              //Redis连接密码
			DB:       0,
		})

		_, err := rdbClient.Ping(ctx).Result()
		if err != nil {
			fmt.Println("redis数据库连接失败")
		} else {
			fmt.Println("redis数据库连接成功")
		}
	}

}

type cacheDb struct{}

// 使用set向redis写入数据
func (c cacheDb) Set(key string, value interface{}, expiration int) {
	//如果redisEnable为true的，才连接redis缓存
	if redisEnable {

		//将保存的value数据转换成json格式数据
		v, err := json.Marshal(value)
		if err == nil {
			//因为set存储的value值只能存储字符串类型，所以需要将其转换成string类型进行存储
			rdbClient.Set(ctx, key, string(v), time.Duration(expiration)*time.Second)
		}
	}
}

// 使用get方法获取redis中的数据
func (c cacheDb) Get(key string, obj interface{}) bool {

	//如果redisEnable为true的，才连接redis缓存
	if redisEnable {
		//使用Get获取redis对应key的value数据
		valueStr, err1 := rdbClient.Get(ctx, key).Result()
		//err1!=nil,valueStr不为空则表示获取成功
		if err1 == nil && valueStr != "" {
			//因为上面set设置了将数据转换成json格式的数据，现在需要将json格式的数据进行解码
			err2 := json.Unmarshal([]byte(valueStr), obj)
			return err2 == nil
		}
		return false
	}
	return false

}

// 清楚redis缓存
func (c cacheDb) FlushAll() {
	if redisEnable {
		rdbClient.FlushAll(ctx)
	}
}

var CacheDb = &cacheDb{}
