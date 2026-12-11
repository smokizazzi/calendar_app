package calendar

import (
	"calendarApp/events"
	"errors"
	"fmt"
)

var calEvents = make(map[string]events.Event)

func isExists(ID string) bool {
	_, exists := calEvents[ID]
	if !exists {
		return false
	}
	return exists
}

func AddEvent(title, dateStr string) (events.Event, error) {
	e, err := events.NewEvent(title, dateStr)
	if err != nil {
		return events.Event{}, err
	}
	calEvents[e.ID] = e
	fmt.Println("event added:", e)
	return e, nil
}

func ShowEvents() error {
	if len(calEvents) == 0 {
		return errors.New("calendar is empty")
	}
	fmt.Println("Events:")
	for ID := range calEvents {
		fmt.Println(ID+":", "title:", calEvents[ID].Title, "startAt:", calEvents[ID].StartAt)
	}
	return nil
}

func DeleteEvent(ID string) error {
	if !isExists(ID) {
		return errors.New("event " + ID + " doesn't exist")
	}
	delete(calEvents, ID)
	fmt.Println("event", ID, "deleted")
	return nil
}

func ChangeEvent(ID, newTitle, newDateStr string) error {
	if !isExists(ID) {
		return errors.New("event " + ID + " doesn't exist")
	}
	delete(calEvents, ID)
	e, err := events.NewEvent(newTitle, newDateStr)
	if err != nil {
		return err
	}
	calEvents[ID] = e
	fmt.Println("event", ID, "changed")
	return nil
}
