package user

import (
	"errors"
	"slices"
	"strings"
	"time"
	"example.com/vinyl/database"
	"example.com/vinyl/role"
	"example.com/vinyl/utils"
	"golang.org/x/crypto/bcrypt"
)


func GetUsers(params map[string]string) ([]User, error) {
	db := database.GetDB()
	
	var users		[]User
	var arrayParams []any 

	where := "WHERE "
	if params["id"] != "" {
		where += "u.ID = ? "
		arrayParams = append(arrayParams, params["id"])
	}
	if params["name"] != "" {
		if len(arrayParams) > 0 {
			where += "AND "
		}
		where += "u.name LIKE ? "
		arrayParams = append(arrayParams, "%"+params["name"]+"%")
	}
	if params["username"] != "" {
		if len(arrayParams) > 0 {
			where += "AND "
		}
		where += "u.username LIKE ? "
		arrayParams = append(arrayParams, "%"+params["username"]+"%")
	}
	if params["role"] != "" {
		if len(arrayParams) > 0 {
			where += "AND "
		}
		where += "r.name = ? "
		arrayParams = append(arrayParams, "%"+params["role"]+"%")
	}
	if params["email"] != "" {
		if len(arrayParams) > 0 {
			where += "AND "
		}
		where += "u.email LIKE ? "
		arrayParams = append(arrayParams, "%"+params["email"]+"%")
	}
	if len(arrayParams) == 0 {
		where = ""
	}

	sql := `
		SELECT 
			u.id, u.name, u.username, u.email, r.name, u.created_at, u.updated_at
		FROM user u
		INNER JOIN role r ON r.id = u.role 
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

	_, err := validateUser(user)
	if err != nil {
		return 0, err
	}
	
	user.Created_at  	= time.Now()
	user.Updated_at  	= time.Now()
	passwordHash, err  := HashPassword(user.Password)
	if err != nil {
		return 0, err
	}
	user.Password = passwordHash

	sql := `
		INSERT INTO user (name, username, email, password, role, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?, ?)`

	result, err := db.Exec(sql, user.Name, user.Username, user.Email, user.Password, user.Role, user.Created_at, user.Updated_at)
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

	user.Updated_at = time.Now()

	if user.Password != "" {
		passwordHash, err := HashPassword(user.Password)
		if err != nil {
			return false, err
		}
		user.Password = passwordHash
	}

	_, err := validateUser(user)
	if err != nil {
		return false, err
	}

	sql := `
		UPDATE user  
		SET name = ?, username = ?, email = ?, password = ?, role = ?, updated_at = ?
		WHERE id = ?`
	_, err = db.Exec(sql, user.Name, user.Username, user.Email, user.Password, user.Role, user.Updated_at, user.ID)
	if err != nil {
		return false, err
	}

	return true, nil
}

func GetAdmins() ([]ApiUser, error) {
	db := database.GetDB()

	var apiUsers []ApiUser

	sql := `
		SELECT 
			u.username, ak.api_key
		FROM user u
		INNER JOIN api_keys ak ON u.id = ak.user
		WHERE u.role = 1
		`
	rows, err := db.Query(sql)
	if err != nil {
		return apiUsers, err
	}
	defer rows.Close()

	for rows.Next() {
		var apiUser ApiUser
		if err := rows.Scan(&apiUser.Username, &apiUser.ApiKey); err != nil {
			return apiUsers, err
		}
		apiUsers = append(apiUsers, apiUser)
	}
	if err := rows.Err(); err != nil {
		return apiUsers, err
	}

	return apiUsers, nil
}

func GetAdminsAsMap() (map[string]string, error) {
	adminsMap := make(map[string]string)

	admins, err := GetAdmins()
	if err != nil {
		return adminsMap, err
	}

	for _, admin := range admins {
		adminsMap[admin.Username] = admin.ApiKey
	}

	return adminsMap, nil
}

func GetUserById(id string) (User, error) {
	db := database.GetDB()

	var user User 

	sql := `
		SELECT 
			id, name, username, email, role
		FROM user
		WHERE user.id = ?
		`
	rows, err := db.Query(sql, id)
	if err != nil {
		return user, err
	}
	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(&user.ID, &user.Name, &user.Username, &user.Email, &user.Role); err != nil {
			return user, err
		}
	}
	if err := rows.Err(); err != nil {
		return user, err
	}

	return user, nil
}


func GetUserByUsername(username string) (User, error) {
	db := database.GetDB()

	var user User 

	sql := `
		SELECT 
			id, username, password
		FROM user
		WHERE user.username = ?
		`
	row := db.QueryRow(sql, username)
	
	err := row.Scan(&user.ID, &user.Username, &user.Password)
	if err != nil {
		return user, errors.New("User not found")
	}

	return user, nil
}

func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
    return string(bytes), err
}

func VerifyPassword(password string, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}


func verifyRole(roleString string) (bool, error) {
	rolesMap, err := role.GetRolesAsMap()
	if err != nil {
		return false, err
	}
	rolesKeys, _ := utils.GetKeysAndValues(rolesMap)
	found 	     := slices.Contains(rolesKeys, roleString)
	if !found {
		roles 		:= utils.MapToSlice(rolesMap)
		rolesString := strings.Join(roles, ", ")
		return false, errors.New("the user role must be one of those: ["+rolesString+"]")
	}

	return true, nil
}

func validateUser(user User) (bool, error) {
	_, err := verifyRole(user.Role)
	if err != nil {
		return false, err
	}

	if strings.Contains(user.Username, " ") {
		return false, errors.New("the username can't contain space")
	}

	return true, nil
}