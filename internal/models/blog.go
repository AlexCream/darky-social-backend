package models

import (
	"database/sql"
	"fmt"
	"net/http"
)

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

func (m *BlogsModel) ChangeBlogVisibility(blogID string, userID int) (bool, int, error) {
	var authorID int
	stmt := `SELECT AuthorOf(?);`
	err := m.DB.QueryRow(stmt, blogID).Scan(&authorID)
	if err != nil {
		if err == sql.ErrNoRows {
			return true, http.StatusNotFound, fmt.Errorf("este blog no existe")
		}
		return false, http.StatusInternalServerError, err
	}

	if authorID != userID {
		return true, http.StatusUnauthorized, fmt.Errorf("no eres el autor de este post")
	}

	stmt = `CALL TogglePostStatus(?);`
	_, err = m.DB.Exec(stmt, blogID)
	if err != nil {
		return false, http.StatusInternalServerError, err
	}

	return true, http.StatusOK, nil
}

func (m *BlogsModel) GetBlogStatusByID(blogID string) (bool, error) {
	var status bool
	stmt := `SELECT BlogStatus(?);`
	err := m.DB.QueryRow(stmt, blogID).Scan(&status)
	if err != nil {
		if err == sql.ErrNoRows {
			return true, fmt.Errorf("el blog no existe")
		}
		return false, err
	}
	return status, nil
}
