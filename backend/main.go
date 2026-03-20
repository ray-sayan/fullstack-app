package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

var db *sql.DB

func getUsers(w http.ResponseWriter, r *http.Request) {
	rows, _ := db.Query("SELECT id, name FROM users")

	var users []User
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name)
		users = append(users, u)
	}

	json.NewEncoder(w).Encode(users)
}

func main() {
	var err error

	db, err = sql.Open("mysql", "root:password@tcp(db:3306)/mydb")
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/users", getUsers)

	log.Println("Server running on port 8080")
	http.ListenAndServe(":8080", nil)
}
