package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"errors"
	"strconv"
)

var (
	tasks []Task
	Id = 1
)

func getAll(c *gin.Context) {
	c.JSON(http.StatusOK, tasks)
}

func getById(c *gin.Context) {
	var task Task
	id := c.Param("id")

	if id == "" {
		err := "id is missing"
		c.Error(errors.New(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err})
		return
	}

	for _, t := range tasks {
		if t.ID == id {
			task = t
			break
		}
	}

	c.JSON(http.StatusOK, task)
}

func createTask(c *gin.Context) {
	var task Task

	if err := c.BindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task.Done = false
	task.ID = strconv.Itoa(Id)
	Id++

	if task.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is missing"})
		return
	}

	tasks = append(tasks, task)
	c.JSON(http.StatusCreated, task)
}

func updateTask(c *gin.Context) {
	var task Task
	id := c.Param("id")

	if err := c.BindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}

	if task.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is missing"})
		return
	}

	task.ID = id

	for i, t := range tasks {
		if t.ID == id {
			tasks[i] = task
			c.JSON(http.StatusOK, task)
		}
	}
}