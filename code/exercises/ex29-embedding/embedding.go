// Package embedding is exercise 29.
package embedding

// Animal has a name.
type Animal struct{ Name string }

// Describe returns "<Name> is an animal".
func (a Animal) Describe() string { return a.Name + " is an animal" }

// Dog embeds Animal, so it gets Name and Describe, and adds a breed.
type Dog struct {
	Animal
	Breed string
}

// Describe returns "<Name> is a <Breed>". It shadows Animal.Describe, which
// is still reachable as d.Animal.Describe().
func (d Dog) Describe() string { return d.Name + " is a " + d.Breed }
