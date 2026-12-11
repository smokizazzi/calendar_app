package events

import (
	"errors"
	"time"
	"uuid"

	"github.com/araddon/dateparse"
)

func getNextID() string {
	return uuid.New().String()
}

type Event struct {
	ID      string
	Title   string
	StartAt time.Time
}

func NewEvent(title, dateStr string) (Event, error) {
	if !isValidTitle(title) {
		return Event{}, errors.New("title isn't valid")
	}
	time, err := dateparse.ParseAny(dateStr)
	if err != nil {
		return Event{}, errors.New("wrong date format")
	}
	return Event{
		ID:      getNextID(),
		Title:   title,
		StartAt: time,
	}, nil
}
