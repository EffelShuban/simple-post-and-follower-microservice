package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

var db *sql.DB

type FollowRequest struct {
	FollowerID  string `json:"follower_id"`
	FollowingID string `json:"following_id"`
}

func main() {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS follows (
			id SERIAL PRIMARY KEY,
			follower_id VARCHAR(50) NOT NULL,
			following_id VARCHAR(50) NOT NULL,
			UNIQUE(follower_id, following_id)
		);
	`)
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	log.Println("Connected to Postgres!")

	http.HandleFunc("POST /follow", followUser)
	http.HandleFunc("GET /following/{user_id}", getFollowing)

	log.Println("Relationship Service running on :8080")
	http.ListenAndServe(":8080", nil)
}

func followUser(w http.ResponseWriter, r *http.Request) {
	var req FollowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := db.Exec("INSERT INTO follows (follower_id, following_id) VALUES ($1, $2)", req.FollowerID, req.FollowingID)
	if err != nil {
		http.Error(w, "Could not follow user (already following?)", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func getFollowing(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("user_id")

	rows, err := db.Query("SELECT following_id FROM follows WHERE follower_id = $1", userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var following []string
	for rows.Next() {
		var id string
		// It's important to handle scan errors. Silently continuing could
		// result in incomplete data being returned to the client.
		if err := rows.Scan(&id); err != nil {
			log.Printf("Error scanning following_id: %v", err)
			http.Error(w, "Failed to read data from database", http.StatusInternalServerError)
			return
		}
		following = append(following, id)
	}

	// Always check for errors that may have occurred during iteration.
	if err = rows.Err(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(following)
}
