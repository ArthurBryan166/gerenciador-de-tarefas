package repositories

import (
	"fmt"
	"github.com/ArthurBryan166/gerenciador-de-tarefas/internal/models"
)

func AddTask() models.Tasks{
	var title string
	var task string

	fmt.Print("What is the title of your new task?\n>> ")
	fmt.Scan(title)

	fmt.Print("Write your new task\n>> ")
	fmt.Scan(task)

	newTask := models.Tasks{
		Title: title,
		Task: task,
		Completed: false,
	}

	return newTask
}