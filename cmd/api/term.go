package main

import (
	"database/sql"
	"fmt"
	"time"
)

/*
A term is an individual item
It consists of:
- A unique id
- A string of the term
- The definition of the term
- The kana reading for this term
- The kanji reading for this term (if applicable)
- The id of the user who created this term (null if made by system)
- An example of the term being used
- The user's current progress on this term
- The category of this term
*/

type Term struct {
	Id            int64
	Term          string
	Definition    string
	Kana_reading  string
	Kanji_reading sql.NullString
	Created_by    sql.NullInt64
	Created_at    time.Time
}

// toString method for Term
func (t Term) String() string {
	return fmt.Sprintf(
		`
		id %d
		term %s
		definition %s
		kana_reading %s
		kanji_reading %v
		created_by %v
		created_at %v
		`,
		t.Id,
		t.Term,
		t.Definition,
		t.Kana_reading,
		t.Kanji_reading,
		t.Created_by,
		t.Created_at,
	)
}

/*
A set is a named group of terms for the user to learn
It consists of:
- A name for the set
- A slice of the items in this set
- Whether or not this set is currently in progress
- Whether or not this set can be edited (differentiates pre-made and custom sets)
*/
type Set struct {
	Name       string //required
	Id         int    //protected
	InProgress bool   //protected
	Editable   bool   //protected
	Terms      []Term //required
}

// toString method for a Set
func (s Set) String() string {
	return fmt.Sprintf(
		`
		Name: %s
		Id: %d
		InProgress: %t
		Editable: %t
		Terms: %s
		`,
		s.Name,
		s.Id,
		s.InProgress,
		s.Editable,
		s.Terms)
}
