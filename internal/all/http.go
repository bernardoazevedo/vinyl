package all

import (
	"log"
	"net/http"
	"sync"
	"time"

	"example.com/vinyl/internal/album"
	"example.com/vinyl/internal/game"
	"example.com/vinyl/internal/role"
	"example.com/vinyl/internal/user"
	"github.com/gin-gonic/gin"
)

func HttpGetAll(c *gin.Context) {
	getSync(c)
	getAsync(c)
}

func getAsync(c *gin.Context) {
	defer duration(track("getAsync"))

	var wg sync.WaitGroup

	usersCh := make(chan []user.User)
	albumsCh := make(chan []album.AlbumFormatted)
	rolesCh := make(chan []role.Role)
	gamesCh := make(chan []game.Game)
	gamesCh1 := make(chan []game.Game)
	gamesCh2 := make(chan []game.Game)

	wg.Add(1)
	go func() {
		defer wg.Done()

		users, err := user.GetUsers(make(map[string]string))
		if err != nil {
			usersCh <- nil
		}
		usersCh <- users
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		roles, err := role.GetRoles(make(map[string]string))
		if err != nil {
			rolesCh <- nil
		}
		rolesCh <- roles
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		albums, err := album.GetAlbums(make(map[string]string))
		if err != nil {
			albumsCh <- nil
		}
		albumsCh <- albums
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		games, err := game.GetGames()
		if err != nil {
			gamesCh <- nil
		}

		gamesCh <- games
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()

		games, err := game.GetGames()
		if err != nil {
			gamesCh1 <- nil
		}

		gamesCh1 <- games
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()

		games, err := game.GetGames()
		if err != nil {
			gamesCh2 <- nil
		}

		gamesCh2 <- games
	}()

	users := <-usersCh
	albums := <-albumsCh
	roles := <-rolesCh
	games := <-gamesCh
	games1 := <-gamesCh1
	games2 := <-gamesCh2
	wg.Wait()

	c.IndentedJSON(http.StatusOK, gin.H{
		"Amethod": "async",
		"users":   len(users),
		"albums":  len(albums),
		"roles":   len(roles),
		"games":   len(games),
		"games1":  len(games1),
		"games2":  len(games2),
	})
}

func getSync(c *gin.Context) {
	defer duration(track("getSync"))

	users, err := user.GetUsers(make(map[string]string))
	if err != nil {
		users = nil
	}

	roles, err := role.GetRoles(make(map[string]string))
	if err != nil {
		roles = nil
	}

	albums, err := album.GetAlbums(make(map[string]string))
	if err != nil {
		albums = nil
	}

	games, err := game.GetGames()
	if err != nil {
		games = nil
	}
	games1, err := game.GetGames()
	if err != nil {
		games1 = nil
	}
	games2, err := game.GetGames()
	if err != nil {
		games2 = nil
	}

	c.IndentedJSON(http.StatusOK, gin.H{
		"Amethod": "sync",
		"users":   len(users),
		"albums":  len(albums),
		"roles":   len(roles),
		"games":   len(games),
		"games1":  len(games1),
		"games2":  len(games2),
	})
}

func track(msg string) (string, time.Time) {
	return msg, time.Now()
}

func duration(msg string, start time.Time) {
	log.Printf("%v: %v\n", msg, time.Since(start))
}
