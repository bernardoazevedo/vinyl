package cache

import (
	"time"

	"example.com/vinyl/internal/key"
)

type Cache struct {
	Item       key.Key   `json:"item"`
	Expires_at time.Time `json:"expires_at"`
}
