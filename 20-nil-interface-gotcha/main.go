package main

import (
	"errors"
	"fmt"
	"math/rand"
)

// --- 1. THE CUSTOM TYPE ---
// TODO: Define a struct 'MyError' that implements the error interface.
type MyError struct {
	msg string
}

func (e *MyError) Error() string {
	return "something went wrong"
}

// TODO: Implement this function so it returns a typed nil pointer.
// It must trigger the 'if err != nil' check in the caller.
func DoThingWrong() error {
	var err *MyError = nil
	if rand.Intn(10)%2 == 0 {
		return err
	}
	return nil
}

// TODO: Implement the idiomatic way to return a true nil error.
func DoThingRight() error {
	if rand.Intn(10)%2 == 0 {
		return &MyError{"something went wrong"}
	}
	return nil
}

func main() {
	err := DoThingWrong()
	fmt.Printf("Wrong approach - Type: %T, Value: %#v\n", err, err)

	if err != nil {
		fmt.Println("Trap Triggered: Interface is not nil!")
	}

	errFixed := DoThingRight()
	if errFixed == nil {
		fmt.Println("Fix Works: Interface is truly nil.")
	}

	// --- 4. SAFE EXTRACTION ---
	wrappedErr := fmt.Errorf("middleware error: %w", DoThingWrong())

	// TODO: Use errors.As to extract the *MyError pointer from wrappedErr.
	var myErr *MyError
	if errors.As(wrappedErr, &myErr) {
		fmt.Println("Extracted the error from the wrapped error.")
	}

}
