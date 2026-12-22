package model

type User struct {
	Id       string `db:"id"`
	Fullname string `db:"fullname"`
	Email    string `db:"email"`
	Password string `db:"password"`
}