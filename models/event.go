package models

type Event struct {
	Id          int
	name        string `binding: "required"`
	description string `binding: "required"`
	location    string `binding: "required"`
	time        string `binding: "required"`
	UserId      int
}

var events = []Event{}

func (e Event) Save() {
	events = append(events, e)
}

func GetAllEvents() []Event {
	return events
}
