package library

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	_, exists := l.Books[b.ID]
	if exists {
		return fmt.Errorf("Book with this ID %s already exists", b.ID)
	}
	l.Books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	b, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("Book with this ID %s does not exist", id)
	}
	if b.IsBorrowed {
		return fmt.Errorf("Book with this ID %s is borrowed", id)
	}
	b.IsBorrowed = true
	l.Books[id] = b
	return nil
}
func (l *Library) ReturnBook(id string) error {
	b, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("Book with this ID %s does not exist", id)
	}
	if !b.IsBorrowed {
		return fmt.Errorf("Book with this ID %s is not borrowed", id)
	}
	b.IsBorrowed = false
	l.Books[id] = b
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, b := range l.Books {
		if !b.IsBorrowed {
			available = append(available, b)
		}
	}
	return available
}

func (l *Library) Run() {
	scanner := bufio.NewScanner(os.Stdin)
	ask := func(s string) string {
		fmt.Print(s)
		scanner.Scan()
		return strings.TrimSpace(scanner.Text())
	}
	for {
		fmt.Println("===Library=== ")
		fmt.Println("1.Add book 2.Borrow 3.Return 4.List available books 0.Exit")
		choice := ask(">")

		switch choice {
		case "1":
			id := ask("ID:")
			title := ask("Title:")
			author := ask("Author:")
			err := l.AddBook(Book{ID: id, Title: title, Author: author})
			if err != nil {
				fmt.Println("Error adding book:", err)
			} else {
				fmt.Println("Book added successfully")
			}
		case "2":
			id := ask("ID:")

			err := l.BorrowBook(id)
			if err != nil {
				fmt.Println("Error", err)
			} else {
				fmt.Println("Book borrowed")
			}
		case "3":
			id := ask("ID:")
			err := l.ReturnBook(id)
			if err != nil {
				fmt.Println("Error", err)
			} else {
				fmt.Println("Book returned")
			}
		case "4":
			books := l.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books")
			} else {
				for _, b := range books {
					fmt.Println("Book:", b.ID)
				}
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
