package itying

import (
	"context"
	"encoding/json"
	"fmt"
	"ginshop02/models"
	"net/http"
	"reflect"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/olivere/elastic/v7"
)

type SearchController struct {
	BaseController
}

// 显示首页
func (con SearchController) Index(c *gin.Context) {
	//查看索引是否存在
	exists, err := models.EsClient.IndexExists("goods").Do(context.Background())
	if err != nil {
		// Handle error
		panic(err)
	}
	//如果索引不存在，则创建索引的映射
	if !exists {
		// Create a new index.
		mapping := `
			{
				"settings":{
					"number_of_shards":1,
					"number_of_replicas":0
				},
				"mappings":{
					"properties": {
						"content": {
							"type": "text",
							"analyzer": "ik_max_word",
							"search_analyzer": "ik_max_word"
						},
						"title": {
							"type": "text",
							"analyzer": "ik_max_word",
							"search_analyzer": "ik_max_word"
						}
					}
				}
			}`
		//创建索引
		_, err := models.EsClient.CreateIndex("goods").Body(mapping).Do(context.Background())
		if err != nil {
			// Handle error
			fmt.Println(err)
		}

		c.String(200, "创建索引成功")
	}
}

// 添加商品数据
func (con SearchController) AddGoods(c *gin.Context) {
	goods := []models.Goods{}
	models.DB.Find(&goods)

	//循环将商品数据全部添加到Elasticsearch全文搜索中
	for i := 0; i < len(goods); i++ {
		//添加数据
		_, err := models.EsClient.Index().
			Index("goods").
			Id(strconv.Itoa(goods[i].Id)).
			BodyJson(goods[i]).
			Do(context.Background())

		if err != nil {
			// Handle error
			panic(err)
		}
	}

	//fmt.Printf("Indexed tweet %s to index %s, type %s\n", addResult.Id, addResult.Index)

	c.JSON(http.StatusOK, gin.H{
		"message": "商品数据添加成功",
		//"id":      addResult.Id,
		//"index":   addResult.Index,
	})
}

// 修改商品数据
func (con SearchController) UpdateGoods(c *gin.Context) {
	goods := []models.Goods{}
	models.DB.Find(&goods)
	goods[0].Title = "我是修改后的数据"

	//修改数据
	_, err := models.EsClient.Update().
		Index("goods").
		Id("19").
		Doc(goods[0]).
		Do(context.Background())

	if err != nil {
		// Handle error
		panic(err)
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "商品修改成功",
	})
}

// 删除商品数据
func (con SearchController) DeleteGoods(c *gin.Context) {
	//删除数据
	_, err := models.EsClient.Delete().
		Index("goods").
		Id("19").
		Do(context.Background())

	if err != nil {
		// Handle error
		panic(err)
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "商品删除成功",
	})
}

// 获取一条数据
func (con SearchController) GetOne(c *gin.Context) {

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recover in f")
			c.String(200, "GetOne Error")
		}
	}()
	//根据ID查询一条数据
	result, err := models.EsClient.Get().
		Index("goods").
		Id("21").
		Do(context.Background())
	if err != nil {
		panic(err)
	}

	goods := models.Goods{}
	json.Unmarshal(result.Source, &goods)
	fmt.Printf("获取到的result为：%#v", goods)

	c.JSON(http.StatusOK, gin.H{
		"message": "查询一条数据成功",
		"goods":   goods,
	})
}

// 查询数据(模糊查询)
func (con SearchController) Query(c *gin.Context) {

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recover in f")
			c.String(200, "GetOne Error")
		}
	}()

	query := elastic.NewMatchQuery("Title", "小米")
	searchResult, err := models.EsClient.Search().
		Index("goods").          // search in index "twitter"
		Query(query).            // specify the query
		Do(context.Background()) // execute
	if err != nil {
		// Handle error
		panic(err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "查询数据成功",
		"searchResult": searchResult,
	})
}

// 分页查询
func (con SearchController) PagingQuery(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recover in f")
			c.String(200, "GetOne Error")
		}
	}()
	page, _ := strconv.Atoi(c.Query("page"))
	if page == 0 {
		page = 1
	}
	pageSize := 2

	query := elastic.NewMatchQuery("Title", "小米")
	searchResult, err := models.EsClient.Search().
		Index("goods"). // search in index "twitter"
		Sort("Id", true).
		Query(query). // specify the query
		From((page - 1) * pageSize).Size(pageSize).
		Do(context.Background()) // execute
	if err != nil {
		// Handle error
		panic(err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "查询数据成功",
		"searchResult": searchResult,
	})
}

// 条件筛选查询
func (con SearchController) FilterQuery(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered in f", r)
			c.String(200, "Query Error")
		}
	}()

	//筛选
	boolQ := elastic.NewBoolQuery()
	boolQ.Must(elastic.NewMatchQuery("Title", "小米")) //模糊查询
	boolQ.Filter(elastic.NewRangeQuery("Id").Gt(19)) //表示id大于19
	boolQ.Filter(elastic.NewRangeQuery("Id").Lt(31)) //表示id小于42
	searchResult, err := models.EsClient.Search().
		Index("goods").
		Sort("Id", true).
		Query(boolQ).
		Do(context.Background())

	if err != nil {
		fmt.Println(err)
	}

	goodsList := []models.Goods{}
	var goods models.Goods
	//使用反射获取数据
	for _, item := range searchResult.Each(reflect.TypeOf(goods)) {
		t := item.(models.Goods) //使用类型断言判断数据类型
		fmt.Printf("Id:%v 标题：%v\n", t.Id, t.Title)
		goodsList = append(goodsList, t)
	}

	c.JSON(200, gin.H{
		"goodsList": goodsList,
	})
}
