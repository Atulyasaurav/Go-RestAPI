package models

import (
	"fmt"

	"atulya.com/api/db"
	"atulya.com/api/utils"
)

type User struct {
	Id       int64
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (u User) Save() error {
	query := `INSERT INTO users(email, password)
    VALUES (?, ?)`

	stmt, err := db.Db.Prepare(query)

	if err != nil {
		fmt.Println("here1")
		return err
	}
	defer stmt.Close()

	hashPassword, err := utils.HashPassword(u.Password)

	if err != nil {
		return err
	}

	result, err := stmt.Exec(u.Email, hashPassword)

	if err != nil {
		fmt.Println("here2")

		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		fmt.Println("here3")
		return err
	}

	u.Id = id

	return err
}

func (u User) IsUserValid() bool {
	query := "SELECT password FROM users WHERE email = ?"
	row := db.Db.QueryRow(query, u.Email)
	var userHashedPassword string

	err := row.Scan(&userHashedPassword)

	if err != nil {
		return false
	}

	isUserValid := utils.ComparePassword(userHashedPassword, u.Password)
	return isUserValid
}
