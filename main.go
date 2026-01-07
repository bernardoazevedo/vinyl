package main

import (
	"log"
	"os"
	"slices"
	"strings"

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
		panic("Error loading .env file")
	}

	err = database.Start()
	if err != nil {
		panic("Error connecting to database")
	}

	router := gin.Default()
	router.Use(corsMiddleware())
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

func corsMiddleware() gin.HandlerFunc {
	// Define allowed origins as a comma-separated string
	originsString := os.Getenv("FRONT_END_URL")
	var allowedOrigins []string
	if originsString != "" {
		// Split the originsString into individual origins and store them in allowedOrigins slice
		allowedOrigins = strings.Split(originsString, ",")
	}

	// Return the actual middleware handler function
	return func(c *gin.Context) {
		// Function to check if a given origin is allowed
		isOriginAllowed := func(origin string, allowedOrigins []string) bool {
			return slices.Contains(allowedOrigins, origin)
		}

		// Get the Origin header from the request
		origin := c.Request.Header.Get("Origin")

		// Check if the origin is allowed
		if isOriginAllowed(origin, allowedOrigins) {
			// If the origin is allowed, set CORS headers in the response
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT")
		}

		// Handle preflight OPTIONS requests by aborting with status 204
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		// Call the next handler
		c.Next()
	}
}
