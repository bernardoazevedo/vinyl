package all

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"example.com/vinyl/internal/album"
	"example.com/vinyl/internal/role"
	"example.com/vinyl/internal/user"
	"github.com/gin-gonic/gin"
)

type Game struct {
	ID 	  	  			 int    `json:"id"`
	Title 	  			 string `json:"title"`
	Thumbnail 			 string `json:"thumbnail"`
	ShortDescription 	 string `json:"short_description"`
	GameUrl     	 	 string `json:"game_url"`
	Genre       	 	 string `json:"genre"`
	Platform    	 	 string `json:"platform"`
	Publisher   	 	 string `json:"publisher"`
	Developer   	 	 string `json:"developer"`
	ReleaseDate 	 	 string `json:"release_date"`
	FreeToGameProfileUrl string `json:"freetogame_profile_url"`
}

func HttpGetAll(c *gin.Context) {
	getAsync(c)
	getSync(c)
}

func getAsync(c *gin.Context) {
	defer duration(track("getAsync"))

	var wg sync.WaitGroup

	usersCh  := make(chan []user.User)
	albumsCh := make(chan []album.AlbumFormatted)
	rolesCh  := make(chan []role.Role)
	gamesCh  := make(chan []Game)
	gamesCh1 := make(chan []Game)
	gamesCh2 := make(chan []Game)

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

		games, err := getGames()
		if err != nil {
			gamesCh <- nil
		}

		gamesCh <- games
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()

		games, err := getGames()
		if err != nil {
			gamesCh1 <- nil
		}

		gamesCh1 <- games
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()

		games, err := getGames()
		if err != nil {
			gamesCh2 <- nil
		}

		gamesCh2 <- games
	}()

	users  := <-usersCh
	albums := <-albumsCh
	roles  := <-rolesCh
	games  := <-gamesCh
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

	games, err := getGames()
	if err != nil {
		games = nil
	}
	games1, err := getGames()
	if err != nil {
		games1 = nil
	}
	games2, err := getGames()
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

func getGames() ([]Game, error) {
	var games []Game

	resp, err := http.Get("https://www.freetogame.com/api/games")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(body, &games)
	if err != nil {
		return nil, err
	}
	return games, nil
}