package models

import (
	"bubble/dao"
)

type Todo struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Status bool   `json:"status"`
}

// 这个Model的增删改查操作都放到这里

func CreateTodo(todo *Todo) (err error) {
	err = dao.DB.Create(todo).Error
	return
}

func GetTodoList() (todoList []*Todo, err error) {
	// todoList 是指针切片，需要传递其地址给 Find 方法
	/**
	在 Go 语言中， 切片是引用类型 ，它的零值是 nil ，但这个 nil 切片是有效的、可以直接使用的。
	当你传递 &todoList 给 GORM 的 Find 方法时：
	- GORM 会自动为这个切片分配内存
	- 然后将查询结果填充到这个切片中
	- 即使 todoList 初始为 nil ，GORM 也能正确处理
	*/
	if err = dao.DB.Find(&todoList).Error; err != nil {
		return nil, err
	}
	return
}

func GetTodoById(id string) (todo *Todo, err error) {
	todo = new(Todo) // 返回值参数不会进行初始化，需要初始化指针
	if err = dao.DB.Where("id=?", id).First(todo).Error; err != nil {
		return nil, err
	}
	return
}

func UpdateTodo(todo *Todo) (err error) {
	err = dao.DB.Save(todo).Error
	return
}

func DeleteTodo(id string) (err error) {
	err = dao.DB.Where("id=?", id).Delete(&Todo{}).Error
	return
}
