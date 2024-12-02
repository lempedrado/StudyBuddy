package main

import (
	"fmt"
)

// define the category of term
type Category string

// valid term categories
const (
	Noun      Category = "Noun"
	Adjective Category = "Adjective"
	Verb      Category = "Verb"
	Phrase    Category = "Phrase"
	None      Category = ""
)

var ValidCategory = []Category{Noun, Adjective, Verb, Phrase, None}

/*
A term is an individual item
It consists of:
- A string of the item being tested
- The definition of the term
- A slice of the kana readings for this term
- The kanji for this term (if applicable)
- An example of the term being used
- The user's current progress on this term
- The category of this term
*/
type Term struct {
	Item       string   //required
	Definition string   //required
	Reading    []string //optional
	Kanji      string   //optional
	Example    string   //optional
	Progress   int      //protected
	Category   Category //optional
}

// Method to validate category
func (t Term) IsValidKind() bool {
	for _, valid := range ValidCategory {
		if t.Category == valid {
			return true
		}
	}
	return false
}

// toString method for Term
func (t Term) String() string {
	return fmt.Sprintf(
		`
		Item: %s
		Definition: %s
		Reading: %s
		Kanji: %s
		Example: %s,
		Progress: %d
		Category: %s
		`,
		t.Item,
		t.Definition,
		t.Reading,
		t.Kanji,
		t.Example,
		t.Progress,
		t.Category)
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
	ID         int    //protected
	InProgress bool   //protected
	Editable   bool   //protected
	Terms      []Term //required
}

// toString method for a Set
func (s Set) String() string {
	return fmt.Sprintf(
		`
		Name: %s
		ID: %d
		InProgress: %t
		Editable: %t
		Terms: %s
		`,
		s.Name,
		s.ID,
		s.InProgress,
		s.Editable,
		s.Terms)
}
