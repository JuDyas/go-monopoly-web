package models

import "time"

type User struct {
	ID          int       `json:"id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	Password    string    `json:"password_hash"`
	Avatar      string    `json:"avatar"`
	PlayedGames int       `json:"played_games"`
	WonGames    int       `json:"won_games"`
	CreatedAt   time.Time `json:"created_at"`
	DeletedAt   time.Time `json:"deleted_at"`
}
