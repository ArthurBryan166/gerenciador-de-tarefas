package services

import "github.com/ArthurBryan166/gerenciador-de-tarefas/internal/models"

func IsCompleted(task models.Tasks) bool{
	if task.Completed{
		return true
	}
	return false
}