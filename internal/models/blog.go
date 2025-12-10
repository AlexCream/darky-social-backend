package models

import (
	"database/sql"
	"fmt"
	"net/http"
)

type BlogsModel struct {
	DB *sql.DB
}

func (m *BlogsModel) InsertNewBlog(blogID string, authorID int, tagIDList []int) error {
	stmt := `CALL CreatePost(?,?)`
	_, err := m.DB.Exec(stmt, blogID, authorID)
	if err != nil {
		return err
	}

	stmt = `INSERT INTO tag_post(tag_id, post_id) VALUES(?,?);`
	for _, tag := range tagIDList {
		_, err = m.DB.Exec(stmt, tag, blogID)
		if err != nil {
			continue
		}
	}
	return err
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

func (m *BlogsModel) GetRecentPosts(offset int) (bool, []string, error) {
	var postsIDs []string
	stmt := `CALL GetRecentPosts(?);`
	rows, err := m.DB.Query(stmt, offset)
	if err != nil {
		return false, postsIDs, err
	}
	defer rows.Close()

	for rows.Next() {
		var postID string
		if err := rows.Scan(&postID); err != nil {
			return false, postsIDs, err
		}
		postsIDs = append(postsIDs, postID)
	}

	// Check for any error during iteration
	if err = rows.Err(); err != nil {
		return false, postsIDs, err
	}
	return true, postsIDs, nil
}

func (m *BlogsModel) GetRecentPostsWhitTagID(offset, tagID int) (bool, []string, error) {
	var postsIDs []string
	stmt := `CALL GetRecentPostsWhitTagID(?,?);`
	rows, err := m.DB.Query(stmt, offset)
	if err != nil {
		return false, postsIDs, err
	}
	defer rows.Close()

	for rows.Next() {
		var postID string
		if err := rows.Scan(&postID); err != nil {
			return false, postsIDs, err
		}
		postsIDs = append(postsIDs, postID)
	}

	// Check for any error during iteration
	if err = rows.Err(); err != nil {
		return false, postsIDs, err
	}
	return true, postsIDs, nil
}

func (m *BlogsModel) GetBlogsOfUser(userID, offset int) (bool, []string, error) {
	var postsIDs []string
	stmt := `CALL GetBlogsOfUser(?,?);`
	rows, err := m.DB.Query(stmt, userID, offset)
	if err != nil {
		return false, postsIDs, err
	}
	defer rows.Close()

	for rows.Next() {
		var postID string
		if err := rows.Scan(&postID); err != nil {
			return false, postsIDs, err
		}
		postsIDs = append(postsIDs, postID)
	}

	// Check for any error during iteration
	if err = rows.Err(); err != nil {
		return false, postsIDs, err
	}
	return true, postsIDs, nil
}

func (m *BlogsModel) GetDraftsOfUser(userID, offset int) (bool, []string, error) {
	var postsIDs []string
	stmt := `CALL GetDraftsOfUser(?,?);`
	rows, err := m.DB.Query(stmt, userID, offset)
	if err != nil {
		return false, postsIDs, err
	}
	defer rows.Close()

	for rows.Next() {
		var postID string
		if err := rows.Scan(&postID); err != nil {
			return false, postsIDs, err
		}
		postsIDs = append(postsIDs, postID)
	}

	// Check for any error during iteration
	if err = rows.Err(); err != nil {
		return false, postsIDs, err
	}
	return true, postsIDs, nil
}

func (m *BlogsModel) AddOrUpdateReaction(userID, stars int, postID string) error {
	stms := `CALL AddOrUpdateReaction(?,?,?);`
	_, err := m.DB.Exec(stms, userID, postID, stars)
	return err
}
