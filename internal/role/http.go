package role

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func HttpGetRoles(c *gin.Context) () {
	params := map[string]string{
		"id": 	c.Query("id"),
		"name":	c.Query("name"),
	}

	roles, err := GetRoles(params)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error searching roles: "+err.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, roles)
}