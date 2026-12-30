// Bit flags: many booleans packed into one integer.
package main

import "fmt"

type Perm uint8

const (
	Read   Perm = 1 << iota // 0001
	Write                   // 0010
	Delete                  // 0100
	Admin                   // 1000
)

func (p Perm) Has(flag Perm) bool { return p&flag != 0 }

func main() {
	var editor Perm = Read | Write // OR sets bits
	fmt.Printf("editor      = %04b\n", editor)
	fmt.Println("can write?   ", editor.Has(Write))
	fmt.Println("can delete?  ", editor.Has(Delete))

	editor |= Delete // grant
	fmt.Printf("+ delete    = %04b\n", editor)

	editor &^= Write // AND NOT (bit clear): revoke
	fmt.Printf("- write     = %04b\n", editor)

	editor ^= Admin // XOR toggles
	fmt.Printf("toggle admin= %04b  admin? %v\n", editor, editor.Has(Admin))
}
