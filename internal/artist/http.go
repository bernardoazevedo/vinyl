package artist

import (
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
)

func HttpGetArtists(c *gin.Context) {
	params := map[string]string{
		"id": 	  c.Query("id"),
		"name":   c.Query("name"),
	}

	artists, err := GetArtists(params)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error searching artists: "+err.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, artists)
}

func HttpPostArtist(c *gin.Context) {
	var artist Artist

	if err := c.BindJSON(&artist); err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error binding artist: "+err.Error()})
		return
	}

	id, err := PostArtist(artist)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error inserting artist"})
		return
	}

	insertedId := strconv.FormatInt(id, 10)
    c.IndentedJSON(http.StatusCreated, gin.H{"message": "id: "+insertedId})
}

func HttpDeleteArtist(c *gin.Context) {
	stringId := c.Param("id")
	id, err  := strconv.ParseInt(stringId, 10, 64)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error parsing id"})
		return
	}

	rowsAffected, err := DeleteArtist(id)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error deleting artist"})
		return
	}

	stringRowsAffected := strconv.FormatInt(rowsAffected, 10)
    c.IndentedJSON(http.StatusOK, gin.H{"message": "Rows affected: "+stringRowsAffected})
}

func HttpEditArtist(c *gin.Context) {
	var artist Artist

	err := c.BindJSON(&artist)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error binding artist: "+err.Error()})
		return
	}
	
	result, err := EditArtist(artist)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error updating artist: "+err.Error()})
		return
	}

    c.IndentedJSON(http.StatusOK, gin.H{"message": result})
}