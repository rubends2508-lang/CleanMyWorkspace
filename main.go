package main

import (
	"fmt"

	"github.com/Mentor-Paris/CleanMyWorkspace"
	"monespacepropre/Clean" 
)

func main() {
	
	workSpace := CleanMyWorkspace.GenererateWorkSpace()

	fmt.Println("=== Souk avant nettoyage ===")
	for _, row := range *workSpace {
		for _, item := range row {
			if item == nil {
				fmt.Print("|nil")
			} else {
				fmt.Printf("|%s", *item)
			}
		}
		fmt.Println("|")
	}

	
	Clean.CleanWorkSpace(workSpace)

	fmt.Println("\n=== Souk après nettoyage ===")
	for _, row := range *workSpace {
		for _, item := range row {
			if item == nil {
				fmt.Print("|nil")
			} else {
				fmt.Printf("|%s", *item)
			}
		}
		fmt.Println("|")
	}

	fmt.Println("\nBien joué, vous avez nettoyé votre espace de travail !")
}
