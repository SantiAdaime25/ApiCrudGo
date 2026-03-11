package main

import (
	"ApiCrudGo/internal/service"
	"ApiCrudGo/internal/store"
	"ApiCrudGo/internal/transport"
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {

	// Conectar a SQLlite

	db, err := sql.Open("sqlite3", "./books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Crear el table is no existe

	q := `CREATE TABLE IF NOT EXISTS books (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    author TEXT NOT NULL
)`

	if _, err := db.Exec(q); err != nil {
		log.Fatal(err.Error())
	}

	// inyectar nuestra dependencias

	bookStore := store.New(db)
	bookService := service.New(bookStore)
	bookHandler := transport.New(bookService)

	// Configurar las rutas

	http.HandleFunc("/books", bookHandler.HandleBooks)
	http.HandleFunc("/books/", bookHandler.HandleBookByID)

	fmt.Println("Listening on port 8080")
	fmt.Println("Api ENDPOINTS: ")
	fmt.Println(" GET /books - Obtener todos los libros")
	fmt.Println(" POST /books - Crear un nuevo libro")
	fmt.Println(" GET /books/{id} - Obtener un libro especifico")
	fmt.Println(" PUT /books/{id} - Actualizar un libro")
	fmt.Println(" DELETE /books/{id} - Borrar un libro")

	// Empezar y escuchar al servidor

	log.Fatal(http.ListenAndServe(":8080", nil))
}
