package models

import (
	"database/sql"
	"fmt"
	"net/http"

	"darky.foxowdv.net/internal/data"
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

func (m *BlogsModel) InsertNewDraft(blogID string, authorID int, tagIDList []int) error {
	stmt := `CALL CreateDraft(?,?)`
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

func (m *BlogsModel) GetRecentPosts(offset, userID int) (bool, []data.RecentPost, error) {
	posts := []data.RecentPost{}

	stmt := `CALL GetFeedOfUser(?,?);`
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

func (m *BlogsModel) GetRecentPostsWhitTagID(offset, tagID, userID int) (bool, []data.RecentPost, error) {
	var posts []data.RecentPost

	stmt := `CALL GetRecentPostsWhitTagID(?,?,?);`
	rows, err := m.DB.Query(stmt, offset, tagID, userID)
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

func (m *BlogsModel) GetBlogsOfUser(userID, offset int) (bool, []data.RecentPost, error) {
	posts := []data.RecentPost{}
	stmt := `CALL GetBlogsOfUser(?,?);`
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

func (m *BlogsModel) GetDraftsOfUser(userID, offset int) (bool, []data.RecentPost, error) {
	posts := []data.RecentPost{}
	stmt := `CALL GetDraftsOfUser(?,?);`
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

func (m *BlogsModel) AddOrUpdateReaction(userID, stars int, postID string) (float32, error) {

	stmt := `CALL AddOrUpdateReaction(?,?,?);`

	var score float32
	err := m.DB.
		QueryRow(stmt, userID, postID, stars).
		Scan(&score)

	if err != nil {
		return 0, err
	}

	return score, nil
}

func (m *BlogsModel) GetBlogScore(blogID string) (float32, error) {
	var stars float32
	stmt := `SELECT GetBlogScore(?);`
	err := m.DB.QueryRow(stmt, blogID).Scan(&stars)
	if err != nil {
		return 0, err
	}

	return stars, err
}

func (m *BlogsModel) GetMyReactionsTo(blogID string, userID int) (int, error) {
	var stars int
	stmt := `SELECT GetMyReactionTo(?,?);`
	err := m.DB.QueryRow(stmt, blogID, userID).Scan(&stars)
	if err != nil {
		return 0, err
	}

	return stars, err
}

func (m *BlogsModel) IsAuthorOf(userID int, blogID string) (bool, error) {
	var creator bool
	stmt := `SELECT IsAuthorOF(?,?);`
	err := m.DB.QueryRow(stmt, userID, blogID).Scan(&creator)
	if err != nil {
		return false, err
	}

	return creator, err
}

func (m *BlogsModel) UpdateTagsOfBlog(tagIDList []int, blogID string) error {
	stmt := `DELETE FROM tag_post WHERE post_id = ?;`
	_, err := m.DB.Exec(stmt, blogID)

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

func (m *BlogsModel) DeleteBlog(blogID string) error {
	stmt := `CALL RealDeleteBlog(?);`
	_, err := m.DB.Exec(stmt, blogID)
	return err
}

func (m *BlogsModel) SetAuthorOfBlogs(blogs *[]data.PostByTitle) error {
	stmt := `SELECT GetUsernameOf(?);`

	for i := range *blogs {
		err := m.DB.
			QueryRow(stmt, (*blogs)[i].AuthorID).
			Scan(&(*blogs)[i].AuthorName)

		if err != nil {
			return err
		}
	}

	return nil
}
