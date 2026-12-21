package dto

import "time"

type UpdateMovie struct {
	Title        string    `json:"title"`
	Release_date time.Time `json:"release_date"`
	Rating       int       `json:"rating"`
	Genre_id     int       `json:"genre_id"`
	Director_id  int       `json:"director_id"`
}