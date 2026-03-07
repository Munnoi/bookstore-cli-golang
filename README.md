# Golang Bookstore CLI

A simple command-line application for managing a bookstore inventory. Built with Go, this CLI tool allows you to add books and list all books stored in a PostgreSQL database.

## Features

- **Add Books**: Add new books to the database with title and author information
- **List Books**: Display all books currently stored in the database
- **PostgreSQL Integration**: Uses a PostgreSQL database for persistent data storage
- **Simple CLI Interface**: Easy-to-use command-line flags for operations

## Prerequisites

- Go 1.24.2 or higher
- PostgreSQL database
- Environment variables configured (see Setup section)

## Dependencies

- [pgx/v5](https://github.com/jackc/pgx) - PostgreSQL driver for Go
- [godotenv](https://github.com/joho/godotenv) - Load environment variables from .env files

## Setup

### 1. Clone the repository
```bash
git clone <repository-url>
cd golang-bookstore-cli
```

### 2. Install dependencies
```bash
go mod download
```

### 3. Configure environment variables

Create a `.env` file in the project root with your PostgreSQL connection details:

```env
DATABASE_URL=postgres://user:password@localhost:5432/bookstore_db
```

Replace `user`, `password`, `localhost`, `5432`, and `bookstore_db` with your actual PostgreSQL credentials.

### 4. Create the database and table

Connect to your PostgreSQL database and create the necessary table:

```sql
CREATE DATABASE bookstore_db;

CREATE TABLE books (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    author VARCHAR(255) NOT NULL,
);
```

## Usage

### Add a book
```bash
go run main.go -option add -book "The Go Programming Language" -author "Alan Donovan and Brian Kernighan"
```

### List all books
```bash
go run main.go -option list
```

### Command-line flags

- `-option` (required): The operation to perform (`add` or `list`)
- `-book`: Title of the book (required when using `add` option)
- `-author`: Author of the book (required when using `add` option)

## Example

```bash
# Add a book
$ go run main.go -option add -book "1984" -author "George Orwell"
Added book: 1984 by George Orwell
Book added successfully!

# List all books
$ go run main.go -option list
Books:
- 1984 by George Orwell
- The Go Programming Language by Alan Donovan and Brian Kernighan
```

## Error Handling

The application provides helpful error messages in the following scenarios:

- Missing or invalid database connection details
- Missing required command-line flags
- Database operation failures

## Building

To build a standalone executable:

```bash
go build -o bookstore-cli main.go
```

Then run it:
```bash
./bookstore-cli -option list
```

## Project Structure

```
golang-bookstore-cli/
├── main.go          # Main application code
├── go.mod           # Go module file
├── go.sum           # Go dependencies checksum
├── .env             # Environment variables (not tracked in git)
├── .gitignore       # Git ignore rules
└── README.md        # This file
```

## License

This project is provided as-is for learning and development purposes.

## Contributing

Feel free to fork this project and submit pull requests for any improvements or bug fixes.
