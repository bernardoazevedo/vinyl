package role

import "example.com/vinyl/internal/database"

func PostRole(role Role) (int64, error) {
	db := database.GetDB()

	sql := `
		INSERT INTO role (name, created_at, updated_at)
	 	VALUES
	 		(?, NOW(), NOW())`
	result, err := db.Exec(sql, role.Name)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetRoles(params map[string]string) ([]Role, error) {
	db := database.GetDB()

	var roles []Role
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
		` + where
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
