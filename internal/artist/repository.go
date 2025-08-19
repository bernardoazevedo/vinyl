package artist

import "example.com/vinyl/internal/database"

func GetArtists(params map[string]string) ([]Artist, error) {
	db := database.GetDB()

	var artists []Artist
	var arrayParams []any

	where := "WHERE "
	if params["id"] != "" {
		where += "ID = ? "
		arrayParams = append(arrayParams, params["id"])
	}
	if params["name"] != "" {
		if len(arrayParams) > 0 {
			where += "AND "
		}
		where += "name LIKE ? "
		arrayParams = append(arrayParams, "%"+params["name"]+"%")
	}
	if len(arrayParams) == 0 {
		where = ""
	}

	sql := `
		SELECT 
			id, name
		FROM artist
		` + where
	rows, err := db.Query(sql, arrayParams...)
	if err != nil {
		return artists, err
	}
	defer rows.Close()

	for rows.Next() {
		var artist Artist
		if err := rows.Scan(&artist.ID, &artist.Name); err != nil {
			return artists, err
		}
		artists = append(artists, artist)
	}
	if err := rows.Err(); err != nil {
		return artists, err
	}

	return artists, nil
}

func PostArtist(artist Artist) (int64, error) {
	db := database.GetDB()

	sql := `
		INSERT INTO artist (name) 
		VALUES (?)`

	result, err := db.Exec(sql, artist.Name)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func DeleteArtist(id int64) (int64, error) {
	db := database.GetDB()

	sql := `
		DELETE FROM artist 
		WHERE id = ?`

	result, err := db.Exec(sql, id)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

func EditArtist(artist Artist) (bool, error) {
	db := database.GetDB()

	sql := `
		UPDATE artist  
		SET name = ?
		WHERE id = ?`
	_, err := db.Exec(sql, artist.Name, artist.ID)
	if err != nil {
		return false, err
	}

	return true, nil
}
