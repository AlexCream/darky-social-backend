package models

import (
	"database/sql"
	"strings"
)

type TagsModel struct {
	DB *sql.DB
}

func (m *TagsModel) Insert(tagName string) (int, string, error) {
	stmt := `SELECT GetOrCreateTag(?)`
	var TagId int
	newTagName := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(tagName), " ", ""), "_", ""), ";", ""))
	err := m.DB.QueryRow(stmt, newTagName).Scan(&TagId)
	if err != nil {
		return 0, "", err
	}
	return TagId, newTagName, nil
}

func (m *TagsModel) GetIDByName(tagName string) (int, error) {
	stmt := `SELECT GetOrCreateTag(?)`
	var TagId int
	newTagName := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(tagName), " ", ""), "_", ""), ";", ""))
	err := m.DB.QueryRow(stmt, newTagName).Scan(&TagId)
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
