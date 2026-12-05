package services

import "github.com/ArthurBryan166/gerenciador-de-tarefas/internal/models"

func IsCompleted(task models.Tasks) bool{
	if task.Completed{
		return true
	}
	return false
}

func NextID(tasks []models.Tasks) int {
	next := 0

	for _, task := range tasks{
		if task.ID > next{
			next = task.ID
		}
	}

	return next+1
}

func SequenceID(tasks []models.Tasks) []models.Tasks{
	newTasks := tasks

	for i := range newTasks{
		newTasks[i].ID = i+1
	}

	return newTasks
}

func CountTasks(tasks []models.Tasks) int{
	counter := 0

	for range tasks{
		counter++
	}

	return counter
}

func ExistIndex(tasks []models.Tasks, index int) bool {
	if index < CountTasks(tasks){
		return true
	}
	return false
}