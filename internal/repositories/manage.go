package repositories

import (
	"fmt"
	"github.com/ArthurBryan166/gerenciador-de-tarefas/internal/models"
)

func AddTask() (models.Tasks, error){
	var title string
	var task string

	fmt.Print("What is the title of your new task?\n>> ")
	_, err := fmt.Scan(title)
	if err != nil{
		return models.Tasks{}, err
	}

	fmt.Print("Write your new task\n>> ")
	_, err = fmt.Scan(task)
	if err != nil{
		return models.Tasks{}, err
	}

	newTask := models.Tasks{
		Title: title,
		Task: task,
		Completed: false,
	}

	return newTask, nil
}