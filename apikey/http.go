package apikey

import (
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
)

func HttpGetApiKeys(c *gin.Context) {
	params := map[string]string{
		"id": 	 c.Query("id"),
		"name":  c.Query("name"),
		"email": c.Query("email"),
	}

	apiKeys, err := GetApiKeys(params)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error searching apiKeys: "+err.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, apiKeys)
}

func HttpPostApiKey(c *gin.Context) {
	var apiKey ApiKey

	if err := c.BindJSON(&apiKey); err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error binding apiKey: "+err.Error()})
		return
	}

	id, err := PostApiKey(apiKey)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error inserting apiKey: "+err.Error()})
		return
	}

	insertedId := strconv.FormatInt(id, 10)
    c.IndentedJSON(http.StatusCreated, gin.H{"message": "id: "+insertedId})
}

func HttpDeleteApiKey(c *gin.Context) {
	stringId := c.Param("id")
	id, err  := strconv.ParseInt(stringId, 10, 64)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error parsing id"})
		return
	}

	rowsAffected, err := DeleteApiKey(id)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error deleting apiKey"})
		return
	}

	stringRowsAffected := strconv.FormatInt(rowsAffected, 10)
    c.IndentedJSON(http.StatusOK, gin.H{"message": "Rows affected: "+stringRowsAffected})
}

func HttpEditApiKey(c *gin.Context) {
	var apiKey ApiKey

	err := c.BindJSON(&apiKey)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error binding apiKey: "+err.Error()})
		return
	}
	
	result, err := EditApiKey(apiKey)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error updating apiKey: "+err.Error()})
		return
	}

    c.IndentedJSON(http.StatusOK, gin.H{"message": result})
}

func HttpNewApiKey(c *gin.Context) {
	userId := c.Param("userId")
	
	apiKey, err := NewApiKey(userId)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error inserting apiKey: "+err.Error()})
		return
	}

    c.IndentedJSON(http.StatusCreated, gin.H{"message": apiKey})
}