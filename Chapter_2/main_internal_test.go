package main

import "testing"

// Example_<FunctionName> tests standard output of function
func ExampleMain() {
	main()
	// Output:
	// Hello world
}

func TestGreet_English(t *testing.T) {
	// Preparation phase
	lang := language("en")
	want := "Hello world"

	// Execution phase
	got := greet(lang)

	// Decision phase
	if got != want {
		t.Errorf("expected: %q, got: %q", want, got)
	}
}

func TestGreet_French(t *testing.T) {
	// Preparation phase
	lang := language("fr")
	want := "Bonjour le monde"

	// Execution phase
	got := greet(lang)

	// Decision phase
	if got != want {
		t.Errorf("expected: %q, got: %q", want, got)
	}
}

func TestGreet_Akkadian(t *testing.T) {
	// Akkadian is not implemented yet!
	lang := language("akk")
	want := ""

	got := greet(lang)

	if got != want {
		t.Errorf("expected: %q, got: %q", want, got)
	}
}
