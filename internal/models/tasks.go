package models

type Tasks struct{
	ID int `json:"ID"`
	Title string `json:"Title"`
	Task string `json:"Task"`
	Completed bool `json:"Completed"`
}

var AppTasks []Tasks