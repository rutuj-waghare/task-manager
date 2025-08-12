package main

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func registerRoutes(r *gin.Engine, store *TaskStore) {
	r.POST("/tasks", createTaskHandler(store))
	r.GET("/tasks", listTasksHandler(store))
	r.GET("/tasks/:id", getTaskHandler(store))
	r.DELETE("/tasks/:id", deleteTaskHandler(store))
}

func createTaskHandler(s *TaskStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in CreateTaskInput
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var due *time.Time
		if in.DueDate != "" {
			t, err := time.Parse(time.RFC3339, in.DueDate)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "due_date must be RFC3339"})
				return
			}
			due = &t
		}

		task := &Task{
			Title:       in.Title,
			Description: in.Description,
			DueDate:     due,
		}
		s.Create(task)
		c.JSON(http.StatusCreated, task)
	}
}

func listTasksHandler(s *TaskStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		all := s.GetAll()
		c.JSON(http.StatusOK, all)
	}
}

func getTaskHandler(s *TaskStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		task, err := s.GetByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		c.JSON(http.StatusOK, task)
	}
}

func deleteTaskHandler(s *TaskStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		if err := s.Delete(id); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}
