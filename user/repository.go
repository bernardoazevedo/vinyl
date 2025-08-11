package user

import (
	"errors"
	"strings"
	"time"

	"example.com/vinyl/database"
)

func GetUsers(params map[string]string) ([]User, error) {
	db := database.GetDB()
	
	var users		[]User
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
	if params["username"] != "" {
		if len(arrayParams) > 0 {
			where += "AND "
		}
		where += "username LIKE ? "
		arrayParams = append(arrayParams, "%"+params["username"]+"%")
	}
	if params["role"] != "" {
		if len(arrayParams) > 0 {
			where += "AND "
		}
		where += "role = ? "
		arrayParams = append(arrayParams, "%"+params["role"]+"%")
	}
	if params["email"] != "" {
		if len(arrayParams) > 0 {
			where += "AND "
		}
		where += "email LIKE ? "
		arrayParams = append(arrayParams, "%"+params["email"]+"%")
	}
	if len(arrayParams) == 0 {
		where = ""
	}

	sql := `
		SELECT 
			id, name, username, email, role, created_at, updated_at
		FROM user
		`+where
	rows, err := db.Query(sql, arrayParams...)
	if err != nil {
		return users, err
	}
	defer rows.Close()

	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Name, &user.Username, &user.Email, &user.Role, &user.Created_at, &user.Updated_at); err != nil {
			return users, err
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return users, err
	}

	return users, nil
}

func PostUser(user User) (int64, error) {
	db := database.GetDB()

	if strings.Contains(user.Username, " ") {
		return 0, errors.New("the username can't contain space")
	}
	user.Created_at = time.Now()
	user.Updated_at = time.Now()
	
	sql := `
		INSERT INTO user (name, username, email, role, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?, ?)`

	result, err := db.Exec(sql, user.Name, user.Username, user.Email, user.Role, user.Created_at, user.Updated_at)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func DeleteUser(id int64) (int64, error) {
	db := database.GetDB()

	sql := `
		DELETE FROM user 
		WHERE id = ?`

	result, err := db.Exec(sql, id)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

func EditUser(user User) (bool, error) {
	db := database.GetDB()

	sql := `
		UPDATE user  
		SET name = ?, username = ?, email = ?, role = ?, updated_at = ?
		WHERE id = ?`
	_, err := db.Exec(sql, user.Name, user.Username, user.Email, user.Role, user.Updated_at, user.ID)
	if err != nil {
		return false, err
	}

	return true, nil
}

// func GetAdmins() ([]User, err) {
// 	db := database.GetDB()

// 	sql := `
// 		SELECT 
// 			u.username, ak.api_key
// 		FROM user u
// 		INNER JOIN api_keys ak ON ak.user = u.id

// 		`
// }