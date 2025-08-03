package models

import (
	"github.com/jinzhu/gorm"
	"github.com/Hardik19102003/go-bookstore/pkg/config"
)
// Book represents a book model

var db *gorm.DB

type Book struct {
	gorm.Model
	Title  string `json:"title"`
	Author string `json:"author"`
	Price  string `json:"price"`
}

func init() {
	config.Connect()
	db = config.GetDB()
	db.AutoMigrate(&Book{})
}
// This code defines a Book model and initializes the database connection, ensuring that the Book table is created in the database.

func (b *Book) CreateBook() *Book {
	db.NewRecord(b) // returns true if the record is new
	db.Create(&b)   // creates the book in the database
	return b
}	

func GetAllBooks() []Book {
	var books []Book
	db.Find(&books)
	return books
}

func GetBookByID(id int64) (*Book, *gorm.DB) {
	var getbook Book
	db := db.Where("ID = ?", id).Find(&getbook)
	if db.RowsAffected == 0 {
		return nil, db
	}
	return &getbook, db
}

func DeleteBook(ID int64) (*Book, *gorm.DB) {
	var book Book
	db := db.Where("ID = ?", ID).Delete(&book)
	if db.RowsAffected == 0 {
		return nil, db
	}
	return &book, db
}