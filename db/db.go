package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

var Db *sql.DB
var err error

func InitDb() {
	Db, err = sql.Open("sqlite", "api.db")

	if err != nil {
		fmt.Println(err)
		panic("Unable to connect to db...")
	}

	Db.SetMaxOpenConns(10)
	Db.SetMaxIdleConns(5)
	createTable()
}

func createTable() {

	createUserTable := `
	CREATE TABLE IF NOT EXISTS users(
	    Id INTEGER PRIMARY KEY AUTOINCREMENT,
	    email TEXT UNIQUE                             NOT NULL, 
	    password TEXT NOT NULL
	)`

	_, err := Db.Exec(createUserTable)

	if err != nil {
		fmt.Println("ERRORs: ", err)
		panic("Unable to create user table:")

	}

	createEventTables := `
	CREATE TABLE IF NOT EXISTS events(
	    id INTEGER PRIMARY KEY AUTOINCREMENT,
	    name TEXT NOT NULL,
	    description TEXT NOT NULL,
	    location TEXT NOT NULL,
	    times TEXT NOT NULL,
	    userId INTEGER,
	    FOREIGN KEY(userId) REFERENCES users(id) 
	)
`
	_, err = Db.Exec(createEventTables)

	if err != nil {
		fmt.Println("ERRORs: ", err)
		panic("Unable to create event table:")

	}
}
