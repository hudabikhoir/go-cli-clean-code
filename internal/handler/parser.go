package handler

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/manifoldco/promptui"
)

func promptStringInput(label string) string {
	prompt := promptui.Prompt{
		Label: label,
	}

	res, _ := prompt.Run()
	return strings.TrimSpace(res)
}

func promptIntInput(label string) int {
	for {
		prompt := promptui.Prompt{
			Label: label,
		}

		res, _ := prompt.Run()
		res = strings.TrimSpace(res)

		if res == "" {
			return 0
		}

		val, err := strconv.Atoi(res)
		if err == nil {
			return val
		}

		fmt.Println("Invalid Integer, ry again")
	}
}

func promptFloatInput(label string) float64 {
	for {
		prompt := promptui.Prompt{
			Label: label,
		}

		res, _ := prompt.Run()
		res = strings.TrimSpace(res)

		if res == "" {
			return 0
		}

		val, err := strconv.ParseFloat(res, 64)
		if err == nil {
			return val
		}

		fmt.Println("Invalid Integer, ry again")
	}
}
