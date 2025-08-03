package routes

import (
	"github.com/gorilla/mux"
	"github.com/Hardik19102003/go-bookstore/pkg/controllers"
)

// BookstoreRoutes sets up the routes for the bookstore application
var RegisterBookStoreRoutes = func (router *mux.Router) {
	router.HandleFunc("/book", controllers.GetBooks).Methods("GET")
	router.HandleFunc("/book/{id}", controllers.GetBookByID).Methods("GET")
	router.HandleFunc("/book", controllers.CreateBook).Methods("POST")
	router.HandleFunc("/book/{id}", controllers.UpdateBook).Methods("PUT")
	router.HandleFunc("/book/{id}", controllers.DeleteBook).Methods("DELETE")
}
// This function initializes the routes for the bookstore application, allowing for CRUD operations on books.