package main

import (
	"log"

	"example.com/vinyl/internal/album"
	"example.com/vinyl/internal/all"
	"example.com/vinyl/internal/artist"
	"example.com/vinyl/internal/database"
	"example.com/vinyl/internal/help"
	"example.com/vinyl/internal/key"
	"example.com/vinyl/internal/middlewares"
	"example.com/vinyl/internal/role"
	"example.com/vinyl/internal/user"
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

	err = database.Start()
	if err != nil {
		log.Fatal("Error connecting to database")
	}

	router := gin.Default()

	loadRoutes(router)

	router.Run(":1234")
}

func loadRoutes(router *gin.Engine) {

	router.POST("/login", user.HttpLogin)

	authorized := router.Group("/admin", middlewares.JwtAuthMiddleware())

	authorized.Any("/help", help.HttpHelp)

	authorized.GET("/albums", album.HttpGetAlbums)
	authorized.POST("/albums", album.HttpPostAlbum)
	authorized.DELETE("/albums/:id", album.HttpDeleteAlbum)
	authorized.PATCH("/albums/:id", album.HttpEditAlbum)

	authorized.GET("/artists", artist.HttpGetArtists)
	authorized.POST("/artists", artist.HttpPostArtist)
	authorized.DELETE("/artists/:id", artist.HttpDeleteArtist)
	authorized.PATCH("/artists/:id", artist.HttpEditArtist)

	authorized.GET("/users", user.HttpGetUsers)
	authorized.POST("/users", user.HttpPostUser)
	authorized.DELETE("/users/:id", user.HttpDeleteUser)
	authorized.PATCH("/users", user.HttpEditUser)

	authorized.GET("/all", all.HttpGetAll)

	authorized.GET("/roles", role.HttpGetRoles)

	authorized.DELETE("/key", key.HttpDelete)
}
