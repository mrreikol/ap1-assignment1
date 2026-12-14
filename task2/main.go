package main

import (
	"errors"
	"fmt"
	"strings"
)

type Book struct {
	ID        int
	Available bool
}

var books = []Book{
	{1, true},
	{2, false},
}

type NotFoundError struct {
	ID int
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("book %d not found", e.ID)
}

type ValidationError struct {
	Field   string
	Problem string
}

func (e ValidationError) Error() string {
	return "invalid " + e.Field + ": " + e.Problem
}

var ErrUnavailable = errors.New("book is not available")

func FindBook(id int) (*Book, error) {
	for i := 0; i < len(books); i++ {
		if books[i].ID == id {
			return &books[i], nil
		}
	}

	return nil, &NotFoundError{ID: id}
}

func BorrowBook(id int, member string) error {
	if strings.TrimSpace(member) == "" {
		return ValidationError{"member", "must not be empty"}
	}

	book, err := FindBook(id)

	if err != nil {
		return fmt.Errorf("borrow book %d: %w", id, err)
	}

	if !book.Available {
		return fmt.Errorf("borrow book %d: %w", id, ErrUnavailable)
	}

	book.Available = false
	return nil
}

func Status(err error) (int, string) {
	var n *NotFoundError
	var v ValidationError

	if err == nil {
		return 200, "OK"
	}

	if errors.As(err, &n) {
		return 404, "Not Found"
	}

	if errors.As(err, &v) {
		return 400, "Bad Request"
	}

	if errors.Is(err, ErrUnavailable) {
		return 409, "Conflict"
	}

	return 500, "Internal Server Error"
}

func checkWrong(ok bool) error {
	var e *NotFoundError
	if !ok {
		e = &NotFoundError{ID: 0}
	}
	return e
}

func checkRight(ok bool) error {
	if !ok {
		return &NotFoundError{ID: 0}
	}
	return nil
}

func borrow(id int, member string) {
	err := BorrowBook(id, member)
	code, text := Status(err)

	fmt.Printf("borrow(%d, %q): %d %s", id, member, code, text)

	if err != nil {
		fmt.Print(": ", err)
	}

	fmt.Println()
}

func main() {
	borrow(1, "Aruzhan")
	borrow(1, "Dias")
	borrow(42, "Dias")
	borrow(2, "  ")

	code, text := Status(errors.New("unknown"))
	fmt.Println("unknown error:", code, text)

	fmt.Println("checkWrong(true) == nil:", checkWrong(true) == nil)
	fmt.Println("checkRight(true) == nil:", checkRight(true) == nil)
}
