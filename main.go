package main

import (
	"context"
	"fmt"
	"log"
	"flag"
	"os"
	"github.com/joho/godotenv"
	"github.com/jackc/pgx/v5"
)

type Book struct {
	Title string
	Author string
}

func connectDB() *pgx.Conn {
	err := godotenv.Load() // Load environment variables from .env file
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	conn, err := pgx.Connect(context.Background(), os.Getenv("DATABASE_URL")) // Connect to the database using the URL from environment variables
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
		os.Exit(1)
	}

	var version string
	if err := conn.QueryRow(context.Background(), "SELECT version()").Scan(&version); err != nil { // Execute a simple query to get the database version
		log.Fatalf("QueryRow failed: %v\n", err)
	}

	log.Printf("Connected to database: %s\n", version)

	return conn
}

func addBook(conn *pgx.Conn, book Book) error {
	_, err := conn.Exec(context.Background(), "INSERT INTO books (title, author) VALUES ($1, $2)", book.Title, book.Author)
	return err
}

func getBooks(conn *pgx.Conn) ([]Book, error) {
	rows, err := conn.Query(context.Background(), "SELECT title, author FROM books")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var book Book
		if err := rows.Scan(&book.Title, &book.Author); err != nil {
			return nil, err
		}
		books = append(books, book)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return books, nil
}

func main() {
	bookTitle := flag.String("book", "", "Add a book")
	bookAuthor := flag.String("author", "", "Author of the book")
	option := flag.String("option", "", "Option to perform (add or list)")
	flag.Parse()

	if *option == "" && (*bookTitle == "" || *bookAuthor == "") {
		fmt.Println("Please provide an option using -option flag (add or list) and if adding a book, provide both book title and author using -book and -author flags.")
		flag.Usage()
		return
	}

	conn := connectDB() // Connect to the database
	defer conn.Close(context.Background()) // Close the database connection when the program exits

	if *option == "list" {
		books, err := getBooks(conn)
		if err != nil {
			fmt.Printf("Error getting books: %v\n", err)
			return
		}
		fmt.Println("Books:")
		for _, book := range books {
			fmt.Printf("- %s by %s\n", book.Title, book.Author)
		}
		return
	}

	book := Book{
		Title: *bookTitle,
		Author: *bookAuthor,
	}

	if book.Title != "" && book.Author != "" {
		fmt.Printf("Added book: %s by %s\n", book.Title, book.Author)
		err := addBook(conn, book)
		if err != nil {
			fmt.Printf("Error adding book: %v\n", err)
		} else {
			fmt.Println("Book added successfully!")
		}
	} else {
		fmt.Println("Please provide both book title and author using -book and -author flags.")
	}
}