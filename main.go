package main

import (
	"bubble/dao"
	"bubble/models"
	"bubble/routers"

	_ "github.com/jinzhu/gorm/dialects/mysql"
)

func main() {
	// 创建数据库
	// sql: CREATE DATABASE bubble
	// 连接数据库
	err := dao.InitMySQL()
	if err != nil {
		panic(err)
	}
	// 程序退出关闭数据库连接
	defer dao.Close()
	// 模型绑定
	dao.DB.AutoMigrate(&models.Todo{}) // 表名：todos
	//  注册路由
	r := routers.SetupRouter()
	r.Run()
}
