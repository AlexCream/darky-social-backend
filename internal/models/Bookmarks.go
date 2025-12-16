package models

import (
	"database/sql"

	"darky.foxowdv.net/internal/data"
)

type BookmarkModel struct {
	DB *sql.DB
}

func (m *BookmarkModel) SqlAddBookmark(user_id int, blog_id string) error {
	stmt := `CALL AddBookmark(?,?);`
	_, err := m.DB.Exec(stmt, user_id, blog_id)
	return err
}

func (m *BookmarkModel) SqlGetBookmarks(userID, offset int) (bool, []data.RecentPost, error) {
	var posts []data.RecentPost
	stmt := `CALL GetBookmarksOfUser(?,?);`
	rows, err := m.DB.Query(stmt, userID, offset)
	if err != nil {
		return false, nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id string
		var rating float32
		var author string
		var reaction int
		var favorite bool

		if err := rows.Scan(&id, &rating, &author, &reaction, &favorite); err != nil {
			return false, nil, err
		}

		post := data.RecentPost{
			ID:         id,
			Rating:     rating,
			AuthorName: author,
			MyReaction: reaction,
			Favorite:   favorite,
		}
		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		return false, nil, err
	}

	return true, posts, nil
}

func (m *BookmarkModel) SqlDeleteBookmark(user_id int, blog_id string) error {
	stmt := `DELETE FROM bookmarks WHERE user_id = ? AND post_id = ?;`
	_, err := m.DB.Exec(stmt, user_id, blog_id)
	return err
}
