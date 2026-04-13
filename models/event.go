package models

import (
	"atulya.com/api/db"
)

type Event struct {
	Id          int64  `json:"id"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
	Location    string `json:"location" binding:"required"`
	Times       string `json:"times" binding:"required"`
	UserId      int    `json:"userId"`
}

var events = []Event{}

func (e *Event) Save() error {

	query := `INSERT INTO events(name, description, location, times, UserId)
    VALUES (?, ?, ?, ?, ?)`

	stmt, err := db.Db.Prepare(query)

	if err != nil {
		return err
	}
	defer stmt.Close()

	// Yahan e.name ki jagah e.Name ho gaya hai
	result, err := stmt.Exec(e.Name, e.Description, e.Location, e.Times, e.UserId)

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
		// Scan mein bhi capital fields use honge
		err := rows.Scan(&event.Id, &event.Name, &event.Description, &event.Location, &event.Times, &event.UserId)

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
	// Scan mein capital fields use honge
	err := row.Scan(&event.Id, &event.Name, &event.Description, &event.Location, &event.Times, &event.UserId)

	if err != nil {
		return nil, err
	}

	return &event, nil
}

func (e Event) Update() error {

	query := `UPDATE events 
				SET name = ?, description = ?, location = ?, times = ?
				WHERE id = ?`

	stmt, err := db.Db.Prepare(query)

	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(e.Name, e.Description, e.Location, e.Times, e.Id)

	return err

}

func (e Event) Delete() error {

	query := `DELETE FROM events WHERE id = ?`
	stmt, err := db.Db.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	_, err = stmt.Exec(e.Id)

	return err

}
