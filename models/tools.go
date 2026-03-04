package models

import (
	"crypto/md5"
	"fmt"
	"html/template"
	"io"
	"math/rand"
	"mime/multipart"
	"os"
	"path"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/gin-gonic/gin"
	"github.com/gomarkdown/markdown"
	. "github.com/hunterhug/go_image"
)

func UnixToTime(timestamp int) string {
	t := time.Unix(int64(timestamp), 0)
	return t.Format("2006-01-02 03:04:05")
}

// 获取今天的日期
func GetDay() string {
	t := time.Now()
	return t.Format("20060102")
}

// 获取当前日期的时间戳毫秒
func GetUnix() int64 {
	return time.Now().Unix()
}

// 获取当前日期的时间戳纳秒
func GetUnixNano() int64 {
	return time.Now().UnixNano()
}

// MD5加密函数
func Md5(str string) string {
	h := md5.New()
	io.WriteString(h, str)
	return fmt.Sprintf("%x", h.Sum(nil))
}

// 将string类型的字符串转换为int类型
func Int(str string) (int, error) {
	n, err := strconv.Atoi(str)
	return n, err
}

// 将int类型的字符串转换为string类型
func String(n int) string {
	str := strconv.Itoa(n)
	return str
}

// 截取字符串的方法
func SubStr(str string, start int, end int) string {
	rs := []rune(str) //将字符串转换为rune类型的切片进行截取操作
	rl := len(rs)     //获取切片的长度
	//如果截取的开始位置小于0，则默认赋值为0
	if start < 0 {
		start = 0
	}
	//如果截取的开始位置大于切片的长度，默认将开始位置赋值为0
	if start > rl {
		start = 0
	}
	//如果截取的结束位置小于0，则默认将截取的结束位置赋值为切片的长度
	if end < 0 {
		end = rl
	}
	//如果截取的结束位置大于切片的长度，默认将截取的结束位置赋值为切片的产犊
	if end > rl {
		end = rl
	}
	//如果截取的开始位置大于结束位置，则将两个变量的值进行交换
	if start > end {
		start, end = end, start
	}

	//返回截取的字符串
	return string(rs[start:end])
}

// 将string类型的字符串转换为Float类型
func Float(str string) (float64, error) {
	n, err := strconv.ParseFloat(str, 64)
	return n, err
}

// 将字符串转换为HTML
func Str2Html(str string) template.HTML {
	return template.HTML(str)
}

// 通过反射获取系统设置中的值
func GetSettingFromColumn(columnName string) string {
	setting := Setting{}
	DB.Find(&setting)

	//通过反射获取值
	v := reflect.ValueOf(setting)
	val := v.FieldByName(columnName).String()
	return val
}

// 获取OSS的状态
func GetOssStatus() int {
	return GetEnvInt("OSS_STATUS", 0)
}

// 上传图片
func UplodImg(c *gin.Context, picName string) (string, error) {

	//根据GetOssStatus()方法获取配置文件中的oss状态判断是否开启OSS
	if GetOssStatus() == 1 {
		return OssUplodImg(c, picName) //调用存储OSS的函数
	} else {
		return LocalUplodImg(c, picName) //调用存储到本地的函数
	}
}

// 格式化图片，判断是否开启了oss
func FormatImag(str string) string {
	//如果配置文件中的状态为1，开启的话，则拼接域名+获取到的oss文件地址
	if GetOssStatus() == 1 {
		return GetSettingFromColumn("OssDomain") + str
	} else {
		return "/" + str
	}
}

// 封装OSS上传的方法，OssUpload
func OssUpload(file *multipart.FileHeader, dst string) (string, error) {
	// 从环境变量获取OSS配置
	endpoint := GetEnv("OSS_ENDPOINT", "")
	accessKey := GetEnv("OSS_ACCESS_KEY_ID", "")
	accessKeySecret := GetEnv("OSS_ACCESS_KEY_SECRET", "")
	bucketName := GetEnv("OSS_BUCKET", "xjmbeegotest1")

	// 创建OSSClient实例。
	client, err := oss.New(endpoint, accessKey, accessKeySecret)
	if err != nil {
		return "", err
	}
	// 获取存储空间。
	bucket, err := client.Bucket(bucketName)
	if err != nil {
		return "", err
	}

	// 读取本地文件。
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	// 上传文件流。
	err = bucket.PutObject(dst, src)
	if err != nil {
		return "", err
	}
	//上传成功，则返回改信息
	return dst, nil
}

// 上传文件到本地
func LocalUplodImg(c *gin.Context, picName string) (string, error) {
	//文件上传，使用FormFile获取文件
	file, err := c.FormFile(picName)

	if err != nil {
		return "", err
	}

	extName := path.Ext(file.Filename) //获取文件的后缀名

	allowExtMap := map[string]bool{
		".jpg":  true,
		".png":  true,
		".gif":  true,
		".jpeg": true,
	}
	//判断获取到的文件后缀名是否存在在map中
	if _, ok := allowExtMap[extName]; !ok {
		return "", err
	}
	//获取今天日期的日期
	day := GetDay()
	dir := "./static/upload/" + day //拼接文件保存路径

	if err := os.MkdirAll(dir, 0666); err != nil {
		return "", err
	}
	//获取当前的时间戳，转换成string和后缀名拼接在一起作为文件的文件名
	fileName := strconv.FormatInt(GetUnixNano(), 10) + extName

	//将文件名和文件的名称拼接在一起
	dst := path.Join(dir, fileName)
	c.SaveUploadedFile(file, dst) //上传文件
	return dst, nil

}

// 上传文件到OSS
func OssUplodImg(c *gin.Context, picName string) (string, error) {
	//文件上传，使用FormFile获取文件
	file, err := c.FormFile(picName)

	if err != nil {
		return "", err
	}

	extName := path.Ext(file.Filename) //获取文件的后缀名

	allowExtMap := map[string]bool{
		".jpg":  true,
		".png":  true,
		".gif":  true,
		".jpeg": true,
	}
	//判断获取到的文件后缀名是否存在在map中
	if _, ok := allowExtMap[extName]; !ok {
		return "", err
	}
	//获取今天日期的日期
	day := GetDay()
	dir := "static/upload/" + day //拼接文件保存路径

	//获取当前的时间戳，转换成string和后缀名拼接在一起作为文件的文件名
	fileName := strconv.FormatInt(GetUnixNano(), 10) + extName

	//将文件名和文件的名称拼接在一起
	dst := path.Join(dir, fileName)
	OssUpload(file, dst) //上传文件到OSS
	return dst, nil

}

// 生成商品缩略图
func ResizeGoodsImage(filename string) {

	extname := path.Ext(filename)

	// 获取缩略图尺寸配置
	ThumbnailSize := strings.ReplaceAll(GetSettingFromColumn("ThumbnailSize"), "，", ",")
	ThumbnailSizeSlice := strings.Split(ThumbnailSize, ",")

	for i := 0; i < len(ThumbnailSizeSlice); i++ {

		//savepath := filename + "_" + ThumbnailSizeSlice[i] + "x" + ThumbnailSizeSlice[i] + extname
		savepath := strings.TrimSuffix(filename, extname) + "_" + ThumbnailSizeSlice[i] + "x" + ThumbnailSizeSlice[i] + extname
		w, _ := Int(ThumbnailSizeSlice[i])
		err := ThumbnailF2F(filename, savepath, w, w)
		if err != nil {
			fmt.Println(err)
		}
	}

}

// 用户计算前端页面显示的切片长度
func Sub(a int, b int) int {
	return a - b
}

// 计算前端页面价格的模板函数
func Mul(price float64, num int) float64 {
	return price * float64(num)
}

// 将markdown解析HTML代码
func FormatAttr(str string) string {

	tempSlice := strings.Split(str, "\n")

	var tempStr string

	for _, v := range tempSlice {
		md := []byte(v)
		output := markdown.ToHTML(md, nil, nil)

		tempStr += string(output)
	}
	return tempStr
}

// 生成4位的随机数
func GetRandomNum() string {
	var str string
	for i := 0; i < 4; i++ {
		currend := rand.Intn(10)
		str += String(currend)
	}
	return str
}

// 获取商品结算的时候订单的OrderId
func GetOrderId() string {
	//获取日期
	template := "20060102150405"
	return time.Now().Format(template) + GetRandomNum()
}
