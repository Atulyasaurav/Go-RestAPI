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
	createTables := `
	CREATE TABLE IF NOT EXISTS events(
	    Id INTEGER PRIMARY KEY AUTOINCREMENT,
	    name TEXT NOT NULL,
	    description TEXT NOT NULL,
	    location TEXT NOT NULL,
	    times TEXT NOT NULL,
	    UserId INTEGER	
	)
`
	_, err := Db.Exec(createTables)

	if err != nil {
		fmt.Println("ERRORs: ", err)
		panic("Unable to create a table:")

	}
}
