package key

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func HttpDelete(c *gin.Context) {
	var key Key

	err := c.BindJSON(&key)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "error parsing key"})
		return
	}

	err = Delete(key.Key)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "error deleting key"})
		return
	}

	c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "key " + key.Key + " purged!"})
}
