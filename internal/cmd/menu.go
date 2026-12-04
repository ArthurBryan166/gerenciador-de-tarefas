package cmd

import(
	"fmt"
)

func Welcome(){
	fmt.Printf("Welcome to the task manager\n")
}

func Menu() (int, error){
	var option int

	fmt.Printf("1 - Add a new task\n2 - List taks\n3 - Mark as done\n4 - Delete a task\n0 - Quit\n>> ")
	_, err := fmt.Scanf("%d", &option)

	if err != nil{
		return -1, err
	}

	if option < 0 || option > 4{
		return -1, fmt.Errorf("incorrect option in menu")
	}

	return option, nil
}