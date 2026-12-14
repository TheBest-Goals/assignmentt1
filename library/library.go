package library

import (
)
type Book struct {
	ID string
	Title string
	author string
	IsBorrowed bool
}
type Library struct{
	books map[string]Book
}

func NewLibrary() *Library{
	return &Library{
		books: make(map[string]Book),
	}
}

