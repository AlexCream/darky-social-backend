package models

import (
	"database/sql"
)

type BookmarkModel struct {
	DB *sql.DB
}

func (m *BookmarkModel) SqlAddBookmark(user_id int, blog_id string) error {
	stmt := `CALL AddBookmark(?,?);`
	_, err := m.DB.Exec(stmt, user_id, blog_id)
	return err
}

func (m *BookmarkModel) SqlGetBookmarks(userID, offset int) (bool, []string, error) {
	var postsIDs []string
	stmt := `CALL GetBookmarksOfUser(?,?);`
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

func (m *BookmarkModel) SqlDeleteBookmark(user_id int, blog_id string) error {
	stmt := `DELETE FROM bookmarks WHERE user_id = ? AND post_id = ?;`
	_, err := m.DB.Exec(stmt, user_id, blog_id)
	return err
}
