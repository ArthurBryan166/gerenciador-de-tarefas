package main

import (
	"fmt"
	"log"

	"github.com/ArthurBryan166/gerenciador-de-tarefas/internal/cmd"
	"github.com/ArthurBryan166/gerenciador-de-tarefas/internal/models"
	"github.com/ArthurBryan166/gerenciador-de-tarefas/internal/repositories"
	"github.com/ArthurBryan166/gerenciador-de-tarefas/internal/services"
)

func main(){
	option := 1

	cmd.Welcome()

	for option != 0{
		option, errMenu := cmd.Menu()
		if errMenu != nil{
			log.Fatal(errMenu)
		}

		if option == 0{
			break
		}

		switch option{
		case 1:
			newTask, err := repositories.AddTask()
			if err != nil{
				log.Fatal(err)
			}
			models.AppTasks = append(models.AppTasks, newTask)
		case 2:
			repositories.ListTasks()
		case 3:
			var id int

			fmt.Print("What task do you want to mark as done? [ID]\n>> ")
			if _, err := fmt.Scanf("%d",  &id); err != nil{
				log.Fatal(err)
			}

			if !services.ExistIndex(models.AppTasks, id-1){
				fmt.Printf("Does not exist this id: %d\n\n", id)
				continue
			}

			err := repositories.CompleteTask(&models.AppTasks[id-1])
			if err != nil{
				fmt.Print(err, "\n")
			}
		case 4:
			var id int

			fmt.Print("What task do you want to delete? [ID]\n>> ")
			if _, err := fmt.Scanf("%d",  &id); err != nil{
				log.Fatal(err)
			}

			if !services.ExistIndex(models.AppTasks, id-1){
				fmt.Printf("Does not exist this id: %d\n\n", id)
				continue
			}

			newTasks := repositories.DeleteTask(models.AppTasks, id)
			
			models.AppTasks = newTasks
		}
	}
}