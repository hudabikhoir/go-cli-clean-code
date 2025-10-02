package main

import (
	"fmt"
	"go-cli-clean-code/internal/handler"
	"go-cli-clean-code/internal/repository"
	"go-cli-clean-code/internal/usecase"

	"github.com/manifoldco/promptui"
)

func main() {
	repoType := promptSelect("Pilih type repository", []string{"memory", "json", "exit"})
	var repo usecase.ItemRepository

	switch repoType {
	case "json":
		repo = repository.NewJSONRepo("data.json")
	case "memory":
		repo = repository.NewMemoryRepo()
	case "exit":
		fmt.Println("Bye")
		return
	}

	uc := usecase.NewItemUseCase(repo)
	handler.RunMenu(uc)
}

func promptSelect(label string, items []string) string {
	prompt := promptui.Select{
		Label: label,
		Items: items,
	}

	_, res, _ := prompt.Run()
	return res
}
