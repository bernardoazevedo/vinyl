package album

import "example.com/vinyl/internal/database"

func GetAlbums(params map[string]string) ([]AlbumFormatted, error) {
	db := database.GetDB()
	var albums []AlbumFormatted
	var arrayParams []any

	where := "WHERE "
	if params["id"] != "" {
		where += "album.ID = ? "
		arrayParams = append(arrayParams, params["id"])
	}
	if params["title"] != "" {
		if len(arrayParams) > 0 {
			where += "AND "
		}
		where += "album.title LIKE ? "
		arrayParams = append(arrayParams, "%"+params["title"]+"%")
	}
	if params["artist"] != "" {
		if len(arrayParams) > 0 {
			where += "AND "
		}
		where += "artist.name LIKE ? "
		arrayParams = append(arrayParams, "%"+params["artist"]+"%")
	}
	if params["price"] != "" {
		if len(arrayParams) > 0 {
			where += "AND "
		}
		where += "album.price = ? "
		arrayParams = append(arrayParams, params["price"])
	}
	if len(arrayParams) == 0 {
		where = ""
	}

	sql := `
		SELECT 
			album.id, album.title, artist.name, album.price 
		FROM album
		INNER JOIN artist ON artist.ID = album.artist
		` + where
	rows, err := db.Query(sql, arrayParams...)
	if err != nil {
		return albums, err
	}
	defer rows.Close()

	for rows.Next() {
		var album AlbumFormatted
		if err := rows.Scan(&album.ID, &album.Title, &album.Artist, &album.Price); err != nil {
			return albums, err
		}
		albums = append(albums, album)
	}
	if err := rows.Err(); err != nil {
		return albums, err
	}

	return albums, nil
}

func PostAlbum(album Album) (int64, error) {
	db := database.GetDB()

	sql := `
		INSERT INTO album (title, artist, price) 
		VALUES (?, ?, ?)`

	result, err := db.Exec(sql, album.Title, album.Artist, album.Price)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func DeleteAlbum(id int64) (int64, error) {
	db := database.GetDB()

	sql := `
		DELETE FROM album 
		WHERE id = ?`

	result, err := db.Exec(sql, id)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

func EditAlbum(album Album) (bool, error) {
	db := database.GetDB()

	sql := `
		UPDATE album  
		SET title = ?, artist = ?, price = ?
		WHERE id = ?`
	_, err := db.Exec(sql, album.Title, album.Artist, album.Price, album.ID)
	if err != nil {
		return false, err
	}

	return true, nil
}
