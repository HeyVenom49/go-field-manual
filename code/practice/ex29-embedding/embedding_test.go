package embedding

import "testing"

func TestDescribe(t *testing.T) {
	a := Animal{Name: "Mittens"}
	if got := a.Describe(); got != "Mittens is an animal" {
		t.Errorf("Animal.Describe() = %q", got)
	}
	d := Dog{Animal: Animal{Name: "Rex"}, Breed: "Labrador"}
	if d.Name != "Rex" {
		t.Errorf("d.Name = %q, want the promoted field \"Rex\"", d.Name)
	}
	if got := d.Describe(); got != "Rex is a Labrador" {
		t.Errorf("Dog.Describe() = %q, want \"Rex is a Labrador\"", got)
	}
	if got := d.Animal.Describe(); got != "Rex is an animal" {
		t.Errorf("d.Animal.Describe() = %q, want the embedded type's method", got)
	}
}
