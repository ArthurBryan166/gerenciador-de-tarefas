package models

type Tasks struct{
	ID int
	Title string
	Task string
	Completed bool
}

var AppTasks []Tasks