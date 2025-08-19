package help

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func HttpHelp(c *gin.Context) {
	routes := []string{
		"GET,POST,PUT,PATCH,HEAD,OPTIONS,DELETE,CONNECT,TRACE: /admin/help",
		"GET:    /admin/roles",
		"GET:    /admin/users",
		"POST:   /admin/users",
		"DELETE: /admin/users/:id",
		"PATCH:  /admin/users/:id",
		"GET:    /admin/apiKeys",
		"POST:   /admin/apiKeys",
		"DELETE: /admin/apiKeys/:id",
		"PATCH:  /admin/apiKeys/:id",
		"GET:    /admin/apiKeys/new/:userId",
		"GET:    /admin/albums",
		"POST:   /admin/albums",
		"DELETE: /admin/albums/:id",
		"PATCH:  /admin/albums/:id",
		"GET:    /admin/artists",
		"POST:   /admin/artists",
		"DELETE: /admin/artists/:id",
		"PATCH:  /admin/artists/:id",
	}

    c.IndentedJSON(http.StatusOK, routes)
}