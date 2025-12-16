package handlers

import (
	"demo-gin/models"
	"demo-gin/store"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func ListUsers(c *gin.Context) {
	users := store.ListUsers()
	c.JSON(http.StatusOK, users)
}

func CreateUser(c *gin.Context) {
	var in models.User
	if err := c.BindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u := store.CreateUser(in.Name, in.Email)
	c.JSON(http.StatusCreated, u)
}

func GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	u, ok := store.GetUser(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, u)
}
