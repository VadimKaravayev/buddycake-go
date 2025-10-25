package models

import (
	"errors"
	"events-rest-app/db"
	"events-rest-app/utils"
)

type User struct {
	ID       int64
	Email    string `binding:"required"`
	Password string `binding:"required"`
}

func (user *User) Save() error {
	query := `INSERT INTO users(email, password) VALUES (?, ?)`

	//?, Prepare, Close, Execute

	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	defer stmt.Close()

	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return err
	}

	result, err := stmt.Exec(user.Email, hashedPassword)

	if err != nil {
		return err
	}

	userId, err := result.LastInsertId()

	user.ID = userId

	return err
}

func (user *User) ValidateCredentials() error {
	query := `
		SELECT id, password 
		FROM users 
		WHERE email = ? 
		LIMIT 1`

	row := db.DB.QueryRow(query, user.Email)

	var retrievedPassword string
	if err := row.Scan(&user.ID, &retrievedPassword); err != nil {
		return err
	}

	if !utils.CheckPasswordHash(retrievedPassword, user.Password) {
		return errors.New("invalid credentials")
	}

	return nil
}
