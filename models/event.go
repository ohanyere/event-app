package models

import (
	"time"
	"event-api/db"
	

)

type Event struct{
	UserId int64
	Id int64
	Name string
	Location string
	DateTime time.Time
	Description string
}



func(e *Event) Save() error{
	query := `
	INSERT INTO events(name, location, user_Id, description, dateTime )
	VALUES(?, ?, ?, ?, ?)
	`
	stmt, err := db.DB.Prepare(query)
	if err != nil{
		return err
	}
	defer stmt.Close()
	result, err := stmt.Exec(e.Name, e.Location, e.UserId, e.Description, e.DateTime)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()

	e.Id = id

	return  err

	
}

func GetAllEvents() ([]Event, error){
	query := "SELECT * FROM events"
	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var Events []Event
	for rows.Next() {
		var events Event
		err := rows.Scan(&events.Name, events.Location, events.UserId, events.Description, events.DateTime)

		if err != nil {
			return  nil, err
		}

		Events = append(Events, events)

		}

		return  Events, nil
}

func GetEvent(id int64)(*Event, error){
	query := "SELECT * FROM events WHERE  USER_Id = ?"
	row := db.DB.QueryRow(query, id)
	var events Event
	err := row.Scan(&events.Name, events.Location, events.UserId, events.Description, events.DateTime)
	if err != nil {
		return  nil, err
	}

	return  &events, nil

}

func(event *Event) UpdateEvent()error{
	query := `
	UPDATE events
	SET name = ?, description = ?, dateTime = ?, location = ?
	WHERE id = ?
	`
	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(event.Name, event.Description, event.DateTime, event.Location)
	
		return err
	
}

func (event *Event) DeleteEvent() error{
	query := "DELETE FROM events WHERE id = ?"
	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return  err
	}
	defer stmt.Close()
	_, err = stmt.Exec(event.Id)

	return  err


}

func (e *Event) RegisterEvent(user_id int64) error {
	query := "INSERT INTO registions(event_id, user_id) VALUES(?,?)"
	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return  err
	}

	defer stmt.Close()

	_ , err = stmt.Exec(e.Id, user_id)

	if err != nil {
		return  err
	}
	
	return  err	


}