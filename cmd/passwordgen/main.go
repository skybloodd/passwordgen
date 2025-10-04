package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"passwordgen/internal/generator"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Генератор паролів:")
	fmt.Println()

	length := getPasswordLength(reader)

	options := getPasswordOptions(reader)

	password, err := generator.Generate(length, options)

	if err != nil {

		fmt.Printf("Помилка: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Printf("Ваш пароль: %s\n", password)

	fmt.Println()
	fmt.Println("Натисніть Enter для виходу...")

	reader.ReadString('\n')

}

func getPasswordLength(reader *bufio.Reader) int {

	for {

		fmt.Print("Введіть довжину паролю (4-128): ")

		input, _ := reader.ReadString('\n')

		input = strings.TrimSpace(input)

		length, err := strconv.Atoi(input)

		if err != nil {
			fmt.Println("Помилка: введіть числове значення")
			continue
		}

		if length < generator.MinLength || length > generator.MaxLength {
			fmt.Printf("Помилка: довжина повинна бути від %d до %d\n",
				generator.MinLength, generator.MaxLength)
			continue
		}

		return length
	}
}

func getPasswordOptions(reader *bufio.Reader) generator.Options {

	for {
		var opts generator.Options

		fmt.Println()
		fmt.Println("Виберіть категорії символів (y/n):")

		fmt.Print("Малі літери (a-z)? ")
		opts.UseLowercase = readYesNo(reader)

		fmt.Print("Великі літери (A-Z)? ")
		opts.UseUppercase = readYesNo(reader)

		fmt.Print("Цифри (0-9)? ")
		opts.UseDigits = readYesNo(reader)

		fmt.Print("Спеціальні символи (!@#$...)? ")
		opts.UseSpecials = readYesNo(reader)

		if !opts.UseLowercase && !opts.UseUppercase &&
			!opts.UseDigits && !opts.UseSpecials {
			fmt.Println()
			fmt.Println("Помилка: потрібно обрати хоча б одну категорію!")
			continue
		}

		return opts
	}
}

func readYesNo(reader *bufio.Reader) bool {

	for {

		input, _ := reader.ReadString('\n')

		input = strings.ToLower(strings.TrimSpace(input))

		if input == "y" || input == "т" {
			return true
		}

		if input == "n" || input == "н" {
			return false
		}

		fmt.Print("Помилка: введіть 'y' (так) або 'n' (ні): ")

	}
}
