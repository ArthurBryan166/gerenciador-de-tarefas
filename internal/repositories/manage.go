package repositories

import (
	"fmt"
	"bufio"
	"os"
	"github.com/ArthurBryan166/gerenciador-de-tarefas/internal/models"
	"github.com/ArthurBryan166/gerenciador-de-tarefas/internal/services"
)

func AddTask() (models.Tasks, error){
	var title string
	var task string
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("What is the title of your new task?\n>> ")

	scanner.Scan()

	err := scanner.Err()
	if err != nil{
		return models.Tasks{}, err
	}

	title = scanner.Text()

	fmt.Print("Write your new task\n>> ")
	
	scanner.Scan()

	err = scanner.Err()
	if err != nil{
		return models.Tasks{}, err
	}

	task = scanner.Text()

	newTask := models.Tasks{
		ID: services.NextID(models.AppTasks),
		Title: title,
		Task: task,
		Completed: false,
	}

	return newTask, nil
}

func ListTasks(){
	fmt.Print("\n")
	for _, task := range models.AppTasks{
		fmt.Printf("Title: %s - ID: %d\nCompleted?: %s\nTask:\n%s\n\n",
		task.Title,
		task.ID,
		func(completed bool) string{
			if completed{
				return "Yes"
			}
			return "No"
		}(task.Completed),
		task.Task,
		)
	}
}

func CompleteTask(task *models.Tasks) error{
	if !services.IsCompleted(*task){
		task.Completed = true
		return nil
	}

	return fmt.Errorf("the taks was already complete")
}

func DeleteTask(tasks []models.Tasks, id int) []models.Tasks{
    newTasks := append(tasks[:id-1], tasks[id:]...)
    newTasks = services.SequenceID(newTasks)

    return newTasks
}