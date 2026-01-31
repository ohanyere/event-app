package models

import (
	"errors"
	"event-api/db"
	"event-api/utils"
)
type User struct{
	ID int64
	Password string `binding:"required"`
	Email string `binding:"required"`
}

func(user *User)SaveUser() error{
	query := `
	INSERT INTO users(password, email)
	VALUES(?, ?)
	`
	stmt, err := db.DB.Prepare(query)
	if err != nil{
		return err
	}
	defer stmt.Close()
	pas, err := utils.HashPassword(user.Password)

	if err != nil {
		return err
	}
	result, err := stmt.Exec(pas, user.Email)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()

	user.ID = id

	return  err

	
}

func (u User)ValidateUser() error{
	query := "SELECT id, password FROM users WHERE email = ?"
	row := db.DB.QueryRow(query, u.Password)
	var retrivedpassword string
	err := row.Scan(&retrivedpassword)
	if err != nil{
		return errors.New("invaid credencial")
	}
	result := utils.CheckPassword(retrivedpassword, u.Password)
	if !result {
		return errors.New("invaid credencial")
	}

	return  nil
}