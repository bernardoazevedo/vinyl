package album

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func HttpGetAlbums(c *gin.Context) {
	params := map[string]string{
		"id":     c.Query("id"),
		"artist": c.Query("artist"),
		"title":  c.Query("title"),
		"price":  c.Query("price"),
	}

	albums, err := GetAlbums(params)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error searching albums: " + err.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, albums)
}

func HttpPostAlbum(c *gin.Context) {
	var a Album

	if err := c.BindJSON(&a); err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error binding album: " + err.Error()})
		return
	}

	id, err := PostAlbum(a)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error inserting album"})
		return
	}

	insertedId := strconv.FormatInt(id, 10)
	c.IndentedJSON(http.StatusCreated, gin.H{"message": "id: " + insertedId})
}

func HttpDeleteAlbum(c *gin.Context) {
	stringId := c.Param("id")
	id, err := strconv.ParseInt(stringId, 10, 64)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error parsing id"})
		return
	}
	rowsAffected, err := DeleteAlbum(id)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error deleting album"})
		return
	}

	stringRowsAffected := strconv.FormatInt(rowsAffected, 10)
	c.IndentedJSON(http.StatusOK, gin.H{"message": "Rows affected: " + stringRowsAffected})
}

func HttpEditAlbum(c *gin.Context) {
	var album Album

	err := c.BindJSON(&album)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error binding album"})
		return
	}

	result, err := EditAlbum(album)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error updating album: " + err.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"message": result})
}
