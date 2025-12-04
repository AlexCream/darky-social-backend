package models

import "database/sql"

type BlogsModel struct {
	DB *sql.DB
}

func (m *BlogsModel) InsertNewBlog(blogID string, authorID int) error {
	stmt := `CALL CreatePost(?,?)`
	_, err := m.DB.Exec(stmt, blogID, authorID)
	if err != nil {
		return err
	}
	return nil
}
