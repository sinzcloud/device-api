package repository

import (
	"database/sql"
	"log"
)

func CreateUserTable() {}

// VerifyCredentials checks if username and password match a user in the database
func VerifyCredentials(username, password string) (bool, error) {
	if DB != nil {
		var dbPassword string
		err := DB.QueryRow("SELECT password FROM users WHERE username = $1", username).Scan(&dbPassword)
		if err == nil {
			return dbPassword == password, nil
		} else if err == sql.ErrNoRows {
			return false, nil
		}
		log.Printf("DB error in VerifyCredentials: %v. Falling back to memory.\n", err)
	}

	// Memory fallback
	if username == "admin" && password == "admin123" {
		return true, nil
	}
	return false, nil
}

