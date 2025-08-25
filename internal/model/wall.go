package model

type Wall struct {
	Posts []Post     `json:"posts"`
	Users []UserView `json:"users"`
}
