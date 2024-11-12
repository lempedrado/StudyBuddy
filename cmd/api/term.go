package main

// define the category of term
type Category string

// valid term categories
const (
	Noun      Category = "Noun"
	Adjective Category = "Adjective"
	Verb      Category = "Verb"
	Phrase    Category = "Phrase"
)

var ValidCategory = []Category{Noun, Adjective, Verb, Phrase}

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
	Item       string
	Definition string
	Reading    []string
	Kanji      string
	Example    string
	Progress   int
	Category   Category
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

/*
A set is a named group of terms for the user to learn
It consists of:
- A name for the set
- A slice of the items in this set
- Whether or not this set is currently in progress
- Whether or not this set can be edited (differentiates pre-made and custom sets)
*/
type Set struct {
	Name       string
	InProgress bool
	Terms      []Term
	Editable   bool
}
