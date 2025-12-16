package models

import (
	"database/sql"
	"fmt"

	"darky.foxowdv.net/internal/data"
)

type FollowersModel struct {
	DB *sql.DB
}

// Seguir a un usuario follow
func (m *FollowersModel) InsertFollow(followsID int, followedID int) (bool, error) {
	var success bool

	err := m.DB.QueryRow(
		"CALL UserFollow(?, ?)",
		followsID, followedID,
	).Scan(&success)

	if err != nil {
		return false, err
	}

	if !success {
		return success, fmt.Errorf("not posible to follow that user")
	}

	return success, nil
}

// Dejar de seguir a un usuario
func (m *FollowersModel) DeleteFollow(followsID int, followedID int) (bool, error) {
	var success bool

	err := m.DB.QueryRow(
		"CALL UserUnFollow(?, ?)",
		followsID, followedID,
	).Scan(&success)

	if err != nil {
		return false, err
	}

	return success, nil
}

// Obtener número de usuarios que un usuario sigue
func (m *FollowersModel) GetFollowingCount(userID int) (int, error) {
	var count int

	err := m.DB.QueryRow(
		"SELECT GetFollowingCount(?)",
		userID,
	).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}

// Obtener número de usuarios que siguen a un usuario
func (m *FollowersModel) GetFollowersCount(userID int) (int, error) {
	var count int

	err := m.DB.QueryRow(
		"SELECT GetFollowersCount(?)",
		userID,
	).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}

// obtener una lista con nombre de usuario y foto de perfil de los usuarios seguidos por un usuario
func (m *FollowersModel) GetFollowedsOf(userID int, page int) ([]data.FollowUserList, error) {
	// offset = page * 20
	rows, err := m.DB.Query("CALL FollowedsOf(?, ?)", userID, page)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var followeds []data.FollowUserList

	for rows.Next() {
		var u data.FollowUserList
		if err := rows.Scan(&u.ID, &u.Username, &u.Picture); err != nil {
			return nil, fmt.Errorf("error escaneando fila: %w", err)
		}
		followeds = append(followeds, u)
	}

	// revisa errores de iteración
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterando filas: %w", err)
	}

	return followeds, nil
}

// obtener una lista con nombre de usuario y foto de perfil de los usuarios que siguen a un usuario
func (m *FollowersModel) GetFollowersOf(userID int, page int) ([]data.FollowUserList, error) {
	// offset = page * 20
	rows, err := m.DB.Query("CALL FollowersOf(?, ?)", userID, page)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var followeds []data.FollowUserList

	for rows.Next() {
		var u data.FollowUserList
		if err := rows.Scan(&u.ID, &u.Username, &u.Picture); err != nil {
			return nil, fmt.Errorf("error escaneando fila: %w", err)
		}
		followeds = append(followeds, u)
	}

	// revisa errores de iteración
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterando filas: %w", err)
	}

	return followeds, nil
}

func (m *FollowersModel) UserFollowUser(MyID int, userID int) (bool, error) {
	var isFollowing bool
	query := "SELECT DoUserFollowsUser(?, ?)"

	err := m.DB.QueryRow(query, MyID, userID).Scan(&isFollowing)

	if err != nil {
		return false, err
	}
	return isFollowing, nil
}

func (m *FollowersModel) GetBlogsOfFolloweds(userID, offset int) ([]data.RecentPost, error) {
	posts := []data.RecentPost{}
	stmt := `CALL GetBlogsOfFolloweds(?,?);`
	rows, err := m.DB.Query(stmt, userID, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id string
		var rating float32
		var author string
		var reaction int
		var favorite bool

		if err := rows.Scan(&id, &rating, &author, &reaction, &favorite); err != nil {
			return nil, err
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
		return nil, err
	}

	return posts, nil
}
