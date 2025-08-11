package main

import (
	"log"

	"example.com/vinyl/album"
	"example.com/vinyl/apikey"
	"example.com/vinyl/artist"
	"example.com/vinyl/database"
	"example.com/vinyl/user"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)


func main() {
	log.SetPrefix("main: ")
	log.SetFlags(0)

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	err = database.Connect()
	if err != nil {
		log.Fatal("Error connecting to database")
	}

    router := gin.Default()

	loadRoutes(router)

    router.Run("localhost:1234")
}

func loadRoutes(router *gin.Engine) {
	// db := database.GetDB()

	authorized := router.Group("/admin", gin.BasicAuth(gin.Accounts{
		"bernardo": "123bernardo",
	}))

    authorized.GET(   "/albums", 	 album.HttpGetAlbums)
    authorized.POST(  "/albums", 	 album.HttpPostAlbum)
    authorized.DELETE("/albums/:id", album.HttpDeleteAlbum)
	authorized.PATCH( "/albums/:id", album.HttpEditAlbum)

	authorized.GET(   "/artists", 	  artist.HttpGetArtists)
    authorized.POST(  "/artists", 	  artist.HttpPostArtist)
    authorized.DELETE("/artists/:id", artist.HttpDeleteArtist)
	authorized.PATCH( "/artists/:id", artist.HttpEditArtist)

	authorized.GET(   "/users", 	user.HttpGetUsers)
    authorized.POST(  "/users", 	user.HttpPostUser)
    authorized.DELETE("/users/:id", user.HttpDeleteUser)
	authorized.PATCH( "/users/:id", user.HttpEditUser)

	authorized.GET(   "/apiKeys", 	  		  apikey.HttpGetApiKeys)
    authorized.POST(  "/apiKeys", 	  		  apikey.HttpPostApiKey)
    authorized.DELETE("/apiKeys/:id", 		  apikey.HttpDeleteApiKey)
	authorized.PATCH( "/apiKeys/:id", 		  apikey.HttpEditApiKey)
	authorized.GET(   "/apiKeys/new/:userId", apikey.HttpNewApiKey)
}

