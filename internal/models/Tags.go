package models

import (
	"database/sql"
	"strings"

	"darky.foxowdv.net/internal/data"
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

//	func (m *TagsModel) GetByOffset(name String, offset int) error {
//		// EN PROCESO
//	}
//
//	func (m *TagsModel) UpdateDescription(TagId int, description String) error {
//		// EN PROCESO
//	}

func (m *TagsModel) GetTopTags(tagName string) ([]data.TagData, error) {
	stmt := `CALL GetTopTags(20,?);`
	filer := tagName + "%"
	rows, err := m.DB.Query(stmt, filer)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tagList []data.TagData

	for rows.Next() {
		var tag data.TagData
		if err := rows.Scan(&tag.ID, &tag.TagName, &tag.Used); err != nil {
			return nil, err
		}
		tagList = append(tagList, tag)
	}

	return tagList, err
}
