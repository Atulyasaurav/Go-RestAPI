package models

import (
	"atulya.com/api/db"
)

type Event struct {
	Id          int64
	name        string `binding: "required"`
	description string `binding: "required"`
	location    string `binding: "required"`
	times       string `binding: "required"`
	UserId      int
}

var events = []Event{}

func (e Event) Save() error {
	query := `INSERT INTO events(name, description, location, times, UserId)
	VALUES (?, ?, ?, ?, ?)`

	stmt, err := db.Db.Prepare(query)

	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(e.name, e.description, e.location, e.times, e.UserId)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()

	e.Id = id

	return err
}

func GetAllEvents() ([]Event, error) {
	var events []Event

	query := "SELECT * FROM events"

	rows, err := db.Db.Query(query)

	defer rows.Close()

	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var event Event
		err := rows.Scan(&event.Id, &event.name, &event.description, &event.location, &event.times, &event.UserId)

		if err != nil {
			return nil, err
		}

		events = append(events, event)
	}
	return events, nil
}

func GetEventById(id int64) (*Event, error) {
	query := `SELECT * FROM events WHERE id=?`
	row := db.Db.QueryRow(query, id)
	var event Event
	err := row.Scan(&event.Id, &event.name, &event.description, &event.location, &event.times, &event.UserId)

	if err != nil {
		return nil, err
	}

	return &event, nil
}
