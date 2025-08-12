package apikey

import (
	"time"
	"example.com/vinyl/database"
	"github.com/google/uuid"
)

func GetApiKeys(params map[string]string) ([]ApiKeyFormatted, error) {
	db := database.GetDB()
	
	var apiKeys		[]ApiKeyFormatted
	var arrayParams []any 

	where := "WHERE "
	if params["id"] != "" {
		where += "ak.ID = ? "
		arrayParams = append(arrayParams, params["id"])
	}
	if params["username"] != "" {
		if len(arrayParams) > 0 {
			where += "AND "
		}
		where += "u.username LIKE ? "
		arrayParams = append(arrayParams, "%"+params["username"]+"%")
	}
	if len(arrayParams) == 0 {
		where = ""
	}

	sql := `
		SELECT 
			ak.id, u.username, ak.api_key, ak.created_at, ak.updated_at, ak.expires_at
		FROM api_keys ak
		INNER JOIN user u ON u.id = ak.user 
		`+where
	rows, err := db.Query(sql, arrayParams...)
	if err != nil {
		return apiKeys, err
	}
	defer rows.Close()

	for rows.Next() {
		var apiKey ApiKeyFormatted
		if err := rows.Scan(&apiKey.ID, &apiKey.Username, &apiKey.ApiKey, &apiKey.Created_at, &apiKey.Updated_at, &apiKey.Expires_at); err != nil {
			return apiKeys, err
		}
		apiKeys = append(apiKeys, apiKey)
	}
	if err := rows.Err(); err != nil {
		return apiKeys, err
	}

	return apiKeys, nil
}

func PostApiKey(apiKey ApiKey) (int64, error) {
	db := database.GetDB()
	
	apiKey.Created_at = time.Now()
	apiKey.Updated_at = time.Now()

	sql := `
		INSERT INTO api_keys (user, api_key, created_at, updated_at, expires_at) 
		VALUES (?, ?, ?, ?, ?)`

	result, err := db.Exec(sql, apiKey.User, apiKey.ApiKey, apiKey.Created_at, apiKey.Updated_at, apiKey.Expires_at)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func DeleteApiKey(id int64) (int64, error) {
	db := database.GetDB()

	sql := `
		DELETE FROM api_keys 
		WHERE id = ?`

	result, err := db.Exec(sql, id)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

func EditApiKey(apiKey ApiKey) (bool, error) {
	db := database.GetDB()

	apiKey.Updated_at = time.Now()

	sql := `
		UPDATE api_keys  
		SET user = ?, api_key = ?, updated_at = ?
		WHERE id = ?`
	_, err := db.Exec(sql, apiKey.User, apiKey.ApiKey, apiKey.Updated_at, apiKey.ID)
	if err != nil {
		return false, err
	}

	return true, nil
}

func NewApiKey(userId string) (ApiKey, error) {
	var apiKey ApiKey
	
	apiKey.ApiKey 	  = uuid.New()
	apiKey.User   	  = userId
	apiKey.Created_at = time.Now()
	apiKey.Updated_at = time.Now()
	apiKey.Expires_at = time.Now()

	_, err := PostApiKey(apiKey)
	if err != nil {
		return apiKey, err
	}

	return apiKey, nil
}