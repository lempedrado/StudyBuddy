package study

import (
	"fmt"
)

/*
A lesson is a named group of terms for the user to learn
It consists of:
- A name for the lesson
- A slice of the items in this lesson
- Whether or not this lesson is currently in progress
- Whether or not this lesson can be edited (differentiates pre-made and custom lessons)
*/
type Lesson struct {
	Name       string //required
	Id         int    //protected
	InProgress bool   //protected
	Editable   bool   //protected
	Terms      []Term //required
}

// toString method for a Lesson
func (l Lesson) String() string {
	return fmt.Sprintf(
		`
		Name: %s
		Id: %d
		InProgress: %t
		Editable: %t
		Terms: %s
		`,
		l.Name,
		l.Id,
		l.InProgress,
		l.Editable,
		l.Terms)
}
