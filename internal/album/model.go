package album

type Album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist int     `json:"artist"`
	Price  float32 `json:"price"`
}

type AlbumFormatted struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float32 `json:"price"`
}
