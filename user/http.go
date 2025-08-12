package user

import (
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
)

func HttpGetUsers(c *gin.Context) {
	params := map[string]string{
		"id": 	 c.Query("id"),
		"name":  c.Query("name"),
		"email": c.Query("email"),
	}

	users, err := GetUsers(params)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error searching users: "+err.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, users)
}

func HttpPostUser(c *gin.Context) () {
	var user User

	if err := c.BindJSON(&user); err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error binding user: "+err.Error()})
		return
	}

	id, err := PostUser(user)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error inserting user: "+err.Error()})
		return
	}

	insertedId := strconv.FormatInt(id, 10)
    c.IndentedJSON(http.StatusCreated, gin.H{"message": "id: "+insertedId})
}

func HttpDeleteUser(c *gin.Context) {
	stringId := c.Param("id")
	id, err  := strconv.ParseInt(stringId, 10, 64)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error parsing id"})
		return
	}

	rowsAffected, err := DeleteUser(id)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error deleting user"})
		return
	}

	stringRowsAffected := strconv.FormatInt(rowsAffected, 10)
    c.IndentedJSON(http.StatusOK, gin.H{"message": "Rows affected: "+stringRowsAffected})
}

func HttpEditUser(c *gin.Context) {
	id := c.Param("id")
	user, err := GetUserById(id)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error searching user: "+err.Error()})
		return
	}
	
	err = c.BindJSON(&user)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error binding user: "+err.Error()})
		return
	}
	
	result, err := EditUser(user)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error updating user: "+err.Error()})
		return
	}

    c.IndentedJSON(http.StatusOK, gin.H{"message": result})
}
