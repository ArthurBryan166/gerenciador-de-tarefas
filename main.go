package main

import (
	"log"

	"github.com/ArthurBryan166/gerenciador-de-tarefas/internal/utils"
)

func main(){
	var option int

	utils.Welcome()

	for option != 0{
		option, errMenu := utils.Menu()
		if errMenu != nil{
			log.Fatal(errMenu)
		}

		if option == 0{
			break
		}

		switch option{
		case 1:
		case 2:
		case 3:
		case 4:

		}
	}
}