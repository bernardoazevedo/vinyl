package cache

import (
	"encoding/json"
	"time"

	"example.com/vinyl/internal/key"
)

func Set(item key.Key, expires_in time.Duration) error {
	cache := Cache{
		Item:       item,
		Expires_at: time.Now().Add(expires_in),
	}
	cacheByte, err := json.Marshal(cache)
	if err != nil {
		return err
	}

	err = key.Set("cache_"+item.Key, string(cacheByte))
	if err != nil {
		return err
	}

	return nil
}

func Get(itemKey string) (Cache, error) {
	var cache Cache

	itemJson, err := key.Get("cache_" + itemKey)
	if err != nil {
		return cache, err
	}

	err = json.Unmarshal([]byte(itemJson), &cache)
	if err != nil {
		return cache, err
	}

	return cache, err
}

func (cache Cache) IsValid() bool {
	valid := cache.Expires_at.After(time.Now())
	return valid
}

func (cache Cache) Invalidate() error {
	cache.Expires_at = time.Now()
	cacheByte, err := json.Marshal(cache)
	if err != nil {
		return err
	}

	err = key.Set("cache_"+cache.Item.Key, string(cacheByte))
	if err != nil {
		return err
	}
	
	return nil
}
