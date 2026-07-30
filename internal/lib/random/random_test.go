package random

import (
	"strings"
	"testing"
)

func TestNewRandomString(t *testing.T) {
	t.Run("correct length", func(t *testing.T) {
		size := 10
		str := NewRandomString(size)

		if len(str) != size {
			t.Errorf("Ожидалась длина %d, но получили %d", size, len(str))
		}
	})

	t.Run("allowed characters", func(t *testing.T) {
		size := 50
		str := NewRandomString(size)

		for _, char := range str {
			if !strings.ContainsRune(letters, char) {
				t.Errorf("Сгенерирован недопустимый символ: %c", char)
			}
		}
	})

	t.Run("randomness", func(t *testing.T) {
		str1 := NewRandomString(15)
		str2 := NewRandomString(15)

		if str1 == str2 {
			t.Errorf("Сгенерированы две одинаковые строки: %s и %s", str1, str2)
		}
	})

	t.Run("zero length", func(t *testing.T) {
		str := NewRandomString(0)

		if str != "" {
			t.Errorf("Для длины 0 ожидалась пустая строка, получили: '%s'", str)
		}
	})
}
