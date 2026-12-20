package model

import (
	"time"
)

type Movie struct {
	Id           	int				`json:"id"`
	Title        	string		`json:"title"`
	Release_date 	time.Time	`json:"release_date"`
	Rating				int				`json:"rating"`
	Genre 				string		`json:"genre"`
	Director 			string		`json:"director"`
}