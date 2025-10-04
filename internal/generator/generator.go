package generator

import (
	"crypto/rand"
	"errors"
	"math/big"
)

type Options struct {
	UseLowercase bool
	UseUppercase bool
	UseDigits    bool
	UseSpecials  bool
}

const (
	lowercaseChars = "abcdefghijklmnopqrstuvwxyz"
	uppercaseChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digitChars     = "0123456789"
	specialChars   = "!@#$%^&*()-_=+[]{}|;:,.<>?/~`"
)

const (
	MinLength = 4
	MaxLength = 128
)

func Generate(length int, opts Options) (string, error) {

	if length < MinLength || length > MaxLength {
		return "", errors.New("довжина паролю повинна бути від 4 до 128 символів")
	}

	pool := ""

	if opts.UseLowercase {
		pool += lowercaseChars
	}

	if opts.UseUppercase {
		pool += uppercaseChars
	}

	if opts.UseDigits {
		pool += digitChars
	}

	if opts.UseSpecials {
		pool += specialChars
	}

	if pool == "" {
		return "", errors.New("потрібно обрати хоча б одну категорію символів")
	}

	var categories []string

	if opts.UseLowercase {
		categories = append(categories, lowercaseChars)
	}
	if opts.UseUppercase {
		categories = append(categories, uppercaseChars)
	}
	if opts.UseDigits {
		categories = append(categories, digitChars)
	}
	if opts.UseSpecials {
		categories = append(categories, specialChars)
	}

	if length < len(categories) {
		return "", errors.New("довжина паролю занадто мала для обраних категорій")
	}

	result := make([]rune, length)

	for i, category := range categories {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(category))))
		if err != nil {
			return "", err
		}
		result[i] = rune(category[idx.Int64()])
	}

	for i := len(categories); i < length; i++ {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(pool))))
		if err != nil {
			return "", err
		}
		result[i] = rune(pool[idx.Int64()])
	}
	for i := len(result) - 1; i > 0; i-- {
		j, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return "", err
		}
		result[i], result[int(j.Int64())] = result[int(j.Int64())], result[i]
	}
	return string(result), nil
}
