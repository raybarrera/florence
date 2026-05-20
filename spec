:: program main

import {
	"async"
	"foo"
}

type rules trait {
	apply()
}

// Declaring a struct type
type game struct {
	// Declares the `fps` field with an arbitrary tag containing the string "some data"
	// Reflection can pull the metadata in the tag.
	int fps	`some data`
}

// Declaring a type based on game
type fpsGame game {}

// Declaring a type using generics
type specialGame<rules T> game {
	// T resolves to rules
	T gameRules
}

// call the generic type `gameRules` `apply()` method. 
// This is possible because the specialGame type generic field is constrained to the rules trait.
specialGame :: fn init() {
	it.gameRules.apply()
}

type specialRules struct {}

specialRules :: fn apply(){
	print("rules applied.")
}

// Attaching a method, start::(), to a pointer of type game.
// the pointer is available in the scope of the function via keyword "it"
*game :: fn start () {
	// Read as "the val at (@) 'it' (where 'it' is a pointer of type game)"
	@it.fps = 60

	//it.fps = 60 // Compile error. A pointer of type game does not have a field named "fps"
	//The ... operator following a function invocation runs it concurrently
	it.Update(0.16)...
}

game :: fn setFps (int newFps) {
	// Since we are operating on a value, there is no need for the @ operator
	it.fps = newFps

	// call method of type game, declared above as a pointer receiver
	it.start()
}

// Implicitly implements the foo::doer trait
game :: fn Update (float64 deltaTime) {
	while true {
		return 
	}
}

fn main (...string argv) {
	c := NewChannel<int32>()
	
	// Create an instance of game
	g := game{}
	
	// Fire off a concurrent invocation of g.start()
	g.start()...
	
	// The concurrent version below does not block
	slowOp(c)...
	i := <- c //i := 5
	print("received channel val:")
	print(i)
	
	// Instantiate generic type and run init
	sr := specialRules{}
	sg := specialGame<specialRules>{
		gameRules: sr,
	}
	sg.init()

	arrayOfNames()
	mapOfPeople()
}

fn slowOp(chan<int32> ch) {
	sleep(10) // sleep for 10ms
	5 -> ch
}

fn arrayOfNames() {
	// separate assignment
	var [string] names
	names = ["Ray", "Cara"]

	//or initialize and assign
	lastNames := ["McIlnay", "Barrera"]
	
	print(names[0])
	print(lastNames[0])
}

fn mapOfPeople() {
	var [string, string] people

	persons := [string, string]{
		"some": "one",
	}
	print(persons["some"])
}

::package foo

type doer trait {
	Update(float64)
}