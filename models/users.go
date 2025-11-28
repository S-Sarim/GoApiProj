package models

import (
	"errors"

	"github.com/S-Sarim/GoApiProj/db"
	"github.com/S-Sarim/GoApiProj/utils"
)

type User struct {
	ID       int64
	Email    string `binding:"required"`
	Password string `binding:"required"`
}

var users = []User{}

func (u *User) Signup() error {
	query := `
	INSERT INTO users 
	(email, password) 
	VALUES (?, ?)
	`
	stmnt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmnt.Close()

	hashedPassword, err := utils.HashPassword(u.Password)
	if err != nil {
		return err
	}

	result, err := stmnt.Exec(u.Email, hashedPassword)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	u.ID = id
	return err
}

func (u *User) Validate() error {
	query := `SELECT id, password FROM users WHERE email = ?`
	row := db.DB.QueryRow(query, u.Email)
	var storedPassword string
	err := row.Scan(&u.ID, &storedPassword)
	if err != nil {
		return errors.New("invalid credentials")
	}
	validPassword := utils.CheckPasswordHash(u.Password, storedPassword)
	if !validPassword {
		return errors.New("invalid credentials")
	}
	return nil
}
