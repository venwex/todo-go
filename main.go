package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/todos", getAll)
	r.GET("/todos/:id", getById)
	r.POST("/todos", createTask)
	r.POST("/todos/:id", updateTask)

	r.Run() // running on port :8080
}

/*
	Get - /todos
	get - /todos:id
	post - /todos
	put - /todos:id
	delete - /todos:id
*/