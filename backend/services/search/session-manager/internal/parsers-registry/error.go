package parsersregistry

import "fmt"

type Error struct {
	ParserName string
	Operation  string
	Err        error
}

func (e Error) Error() string {
	return fmt.Sprintf("Failed to %s for %s: %s", e.Operation, e.ParserName, e.Err)
}
