package repositories

import (
	"fmt"
	"github.com/ArthurBryan166/gerenciador-de-tarefas/internal/models"
	"github.com/ArthurBryan166/gerenciador-de-tarefas/internal/services"
)

func AddTask() (models.Tasks, error){
	var title string
	var task string

	fmt.Print("What is the title of your new task?\n>> ")
	_, err := fmt.Scan(&title)
	if err != nil{
		return models.Tasks{}, err
	}

	fmt.Print("Write your new task\n>> ")
	_, err = fmt.Scan(&task)
	if err != nil{
		return models.Tasks{}, err
	}

	newTask := models.Tasks{
		ID: services.NextID(models.AppTasks),
		Title: title,
		Task: task,
		Completed: false,
	}

	return newTask, nil
}

func ListTasks(){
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
	newTasks := tasks
	
	if services.CountTasks(models.AppTasks) == 1{
		return []models.Tasks{}
	} else {
		newTasks = append(tasks[:id-2], tasks[id-1:]...)
	}
	newTasks = services.SequenceID(newTasks)

	return newTasks
}