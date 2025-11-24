package models

import "database/sql"

type TagsModel struct {
	DB *sql.DB
}

func (m *TagsModel) Insert(tagName string) (int, error) {
	stmt := `SELECT GetOrCreateTag(?)`
	var TagId int
	err := m.DB.QueryRow(stmt, tagName).Scan(&TagId)
	if err != nil {
		return 0, err
	}
	return TagId, nil
}

//
//func (m *TagsModel) Delete(TagId int) error {
//	// EN PROCESO
//}
//
func (m *TagsModel) GetIDByName(tagName string) (int, error) {
	stmt := `CALL GetOrCreateTag(?)`
	var TagId int
	err := m.DB.QueryRow(stmt, tagName).Scan(&TagId)
	if err != nil {
		return 0, err
	}
	return TagId, nil
}

//
//func (m *TagsModel) GetByOffset(name String, offset int) error {
//	// EN PROCESO
//}
//
//func (m *TagsModel) UpdateDescription(TagId int, description String) error {
//	// EN PROCESO
//}
