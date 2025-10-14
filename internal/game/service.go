package game

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"example.com/vinyl/internal/cache"
	"example.com/vinyl/internal/key"
)

func GetGames() ([]Game, error) {
	var games []Game
	hasCache := false

	// checking if exists in cache
	cacheItem, err := cache.Get("games")
	if err != nil || len(cacheItem.Item.Value) == 0 {
		hasCache = false

	} else if cacheItem.IsValid() {
		// checking if cache is not expired
		hasCache = true
		err := json.Unmarshal([]byte(cacheItem.Item.Value), &games)
		if err != nil {
			hasCache = false
		}
	}

	if !hasCache {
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

		// caching this response
		item := key.Key{
			Key: "games",
			Value: string(body),
		}
		err = cache.Set(item, time.Minute / 4)
		if err != nil {
			return nil, err
		}
	}

	return games, nil
}
