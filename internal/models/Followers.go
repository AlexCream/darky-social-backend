package models

import "database/sql"

type FollowersModel struct {
	DB *sql.DB
}

// Insertar follow
func (m *FollowersModel) InsertFollow(followsID int, followedID int) error {
	stmt := `CALL InsertFollow(?, ?)`
	_, err := m.DB.Exec(stmt, followsID, followedID)
	return err
}

// Eliminar follow
func (m *FollowersModel) DeleteFollow(followsID int, followedID int) error {
	stmt := `CALL DeleteFollow(?, ?)`
	_, err := m.DB.Exec(stmt, followsID, followedID)
	return err
}

// Obtener número de followers
func (m *FollowersModel) GetFollowedsCount(userID int) (int, error) {
	stmt := `SELECT GetFollowedsCount(?)`
	var count int

	err := m.DB.QueryRow(stmt, userID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// Obtener número de followers
func (m *FollowersModel) GetFollowersCount(userID int) (int, error) {
	stmt := `SELECT GetFollowersCount(?)`
	var count int

	err := m.DB.QueryRow(stmt, userID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// Obtener IDs de seguidores
func (m *FollowersModel) GetFollowers(userID, offset int) ([]int, error) {
	stmt := `CALL GetFollowers(?, ?)`

	rows, err := m.DB.Query(stmt, userID, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	followers := []int{}

	for rows.Next() {
		var followerID int
		if err := rows.Scan(&followerID); err != nil {
			return nil, err
		}
		followers = append(followers, followerID)
	}

	return followers, nil
}

func (m *FollowersModel) GetFolloweds(userID, offset int) ([]int, error) {
	stmt := `CALL GetFolloweds(?, ?)`

	rows, err := m.DB.Query(stmt, userID, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	followers := []int{}

	for rows.Next() {
		var followerID int
		if err := rows.Scan(&followerID); err != nil {
			return nil, err
		}
		followers = append(followers, followerID)
	}

	return followers, nil
}
