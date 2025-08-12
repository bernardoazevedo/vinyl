package role

import "example.com/vinyl/database"

func GetRoles(params map[string]string) ([]Role, error) {
	db := database.GetDB()
	
	var roles		[]Role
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
			id, name, created_at, updated_at
		FROM role
		`+where
	rows, err := db.Query(sql, arrayParams...)
	if err != nil {
		return roles, err
	}
	defer rows.Close()

	for rows.Next() {
		var role Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Created_at, &role.Updated_at); err != nil {
			return roles, err
		}
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		return roles, err
	}

	return roles, nil
}

func GetRolesAsMap() (map[string]string, error) {
	roles, err := GetRoles(nil)
	if err != nil {
		return nil, err
	}

	rolesMap := make(map[string]string)
	for _, role := range roles {
		rolesMap[role.ID] = role.Name
	}

	return rolesMap, nil
}