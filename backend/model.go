package main

import (
	"database/sql"
	"fmt"
)

var db *sql.DB

func InitializeDB () (error) {
	var err error
	db, err = sql.Open("sqlite3", "test.db")
	if err != nil {
		return err
	}

	_, err = db.Exec(`
	DELETE FROM User;
	DELETE FROM Chat; DELETE FROM User_Chat;
	`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS User (
		id INTEGER PRIMARY KEY,
		username TEXT,
		email TEXT,
		password TEXT
	);
	
	CREATE TABLE IF NOT EXISTS Chat (
		id INTEGER PRIMARY KEY
	);

	CREATE TABLE IF NOT EXISTS User_Chat (
		user_id INTEGER,
		chat_id INTEGER,
		FOREIGN KEY(user_id) REFERENCES User(id)
		FOREIGN KEY(chat_id) REFERENCES Chat(id)
	);
	`)
	if err != nil {
		return err
	}

	return nil
}

func CreateUser(userData CreateUserData) error {
	result, err := db.Exec(`
	INSERT INTO User (username, password)
	values (?, ?)`, userData.Username, userData.Password)
	if err != nil {
		return err
	}

	lastInsertId, err := sql.Result.LastInsertId(result)
	if err != nil {
		return err
	}


	fmt.Println("Last insert id: ", lastInsertId)
	return nil
}
