package models

import (
	"database/sql"

	"darky.foxowdv.net/internal/data"
)

type UserModel struct {
	DB * sql.DB
}

func (m *UserModel) GetUsers() ([]*data.DataUser, error) {
	stmt := `CALL GetUsers();`

	rows, err := m.DB.Query(stmt)//, parametro)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	usersList := []*data.DataUser{}

	for rows.Next() {
		e := &data.DataUser{}
		err := rows.Scan(&e.Id, &e.Email)

		if err != nil {
			return nil, err
		}

		usersList = append(usersList, e)
	}

	if err = rows.Err(); err != nil {
		return nil, err;
	}

	return usersList, err
}

