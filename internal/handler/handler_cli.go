package handler

import (
	"fmt"
	"go-cli-clean-code/internal/usecase"

	"github.com/manifoldco/promptui"
)

func RunMenu(uc *usecase.ItemUseCase) {
	menuItems := []string{"Create", "Exit"}

	for {
		sel := promptSelect("Main menu: ", menuItems)
		switch sel {
		case "Create":
			createItem(uc)
		case "Exit":
			fmt.Println("Bye!")
			return
		}

	}
}

func promptSelect(label string, items []string) string {
	promp := promptui.Select{
		Label: label,
		Items: items,
	}

	_, res, _ := promp.Run()

	return res
}

func createItem(uc *usecase.ItemUseCase) {
	name := promptStringInput("Item Name")
	qty := promptIntInput("Quantity")
	price := promptFloatInput("Price")

	res, err := uc.Create(name, qty, price)
	if err != nil {
		fmt.Println("Failed to create item: ", err)
		return
	}

	fmt.Println("Created item ID ", res.ID)
}
