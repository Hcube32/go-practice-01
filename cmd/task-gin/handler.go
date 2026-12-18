package main

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type createRequest struct {
	Title    string `json:"title" binding:"required"`
	Priority int    `json:"priority" binding:"required,min=1,max=3"`
}

func newRouter(store *Store) *gin.Engine {
	r := baseRouter()
	api := r.Group("/api/v1")
	api.GET("/tasks", listTasks(store))
	api.GET("/tasks/:id", getTask(store))
	api.POST("/tasks", createTask(store))
	return r
}

func listTasks(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement listTasks according to README.md.
		status := c.Query("status")
		if status != "" && status != "new" && status != "done" {
			fail(c, 400, "invalid status")
			return
		}

		priorityStr := c.Query("priority")
		priority := 0
		if priorityStr != "" {
			p, err := strconv.Atoi(priorityStr)
			if err != nil || p < 1 || p > 3 {
				fail(c, 400, "invalid priority")
				return
			}
			priority = p
		}

		tasks := store.list(status)
		if priority != 0 {
			filtered := make([]Task, 0, len(tasks))
			for _, t := range tasks {
				if t.Priority == priority {
					filtered = append(filtered, t)
				}
			}
			tasks = filtered
		}
		if tasks == nil {
			tasks = []Task{}
		}
		c.JSON(200, tasks)
	}
}

func getTask(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement getTask according to README.md.
		id, ok := positiveID(c.Param("id"))
		if !ok {
			fail(c, 400, "invalid id")
			return
		}

		task, found := store.get(id)
		if !found {
			fail(c, 404, "task not found")
			return
		}

		c.JSON(200, task)
	}
}

func createTask(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: implement createTask according to README.md.
		var input createRequest
		if !readJSON(c, &input) {
			return
		}

		title := cleanTitle(input.Title)
		if title == "" {
			fail(c, 400, "empty title")
			return
		}

		task := store.add(title, input.Priority)
		c.JSON(201, task)
	}
}
