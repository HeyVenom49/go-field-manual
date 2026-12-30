// Defined types (type Celsius float64) versus aliases (type Temp = float64).
package main

import (
	"fmt"
	"time"
)

type Celsius float64    // a defined type: new and distinct, underlying type float64
type Fahrenheit float64 // another distinct type with the same underlying type
type Temp = float64     // an alias: just another name for float64

// Defined types can have methods.
func (c Celsius) ToF() Fahrenheit   { return Fahrenheit(c*9/5 + 32) }
func (c Celsius) String() string    { return fmt.Sprintf("%.1f°C", float64(c)) }
func (f Fahrenheit) String() string { return fmt.Sprintf("%.1f°F", float64(f)) }

func boil(c Celsius) bool { return c >= 100 }

func main() {
	reading := 36.6 // float64

	// boil(reading) would not compile: float64 is not Celsius.
	c := Celsius(reading) // explicit conversion: same representation, new meaning
	fmt.Println(c, c.ToF(), boil(c))
	fmt.Println(boil(100)) // untyped constants convert automatically

	var t Temp = reading // alias: Temp IS float64, no conversion
	var f float64 = t
	fmt.Printf("%T %T\n", t, f) // both print float64: the alias name disappears

	// Gotcha: conversion between defined types only checks the representation.
	wrong := Fahrenheit(c) // compiles, but 36.6°C is not 36.6°F
	fmt.Println(wrong, "<- converted the type, not the units; use c.ToF()")

	// A defined type doesn't get the methods of its underlying type...
	type MyDuration time.Duration
	d := MyDuration(90 * time.Second)
	// d.Minutes() would not compile: MyDuration has no methods
	fmt.Println(time.Duration(d).Minutes())

	// ...while an alias has exactly the same methods, because it's the same type.
	type Dur = time.Duration
	var a Dur = 90 * time.Second
	fmt.Println(a.Minutes(), a)
}
