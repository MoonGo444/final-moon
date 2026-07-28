package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func DetectString(text string) (string, error) {
	if text == "" {
		return "", errors.New("Строка текста пуста")
	} else if strings.Contains(text, ".-") || strings.Contains(text, "-.") {
		return morse.ToText(text), nil
	}

	return morse.ToMorse(text), nil
}