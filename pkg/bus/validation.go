package bus

import (
	"errors"
	"strings"
)

var (
	ErrInvalidEventType = errors.New("event type cannot be empty")
	ErrInvalidSender    = errors.New("event sender cannot be empty")
	ErrInvalidVersion   = errors.New("event version cannot be empty")
)

func (e *Event) Validate() error {
	if strings.TrimSpace(e.Type) == "" {
		return ErrInvalidEventType
	}
	if strings.TrimSpace(e.Sender) == "" {
		return ErrInvalidSender
	}
	if strings.TrimSpace(e.Version) == "" {
		return ErrInvalidVersion
	}
	return nil
}
