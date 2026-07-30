package random

import "math/rand/v2"

const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0987654321"

func NewRandomString(size int) string {
	res := make([]byte, size)
	for i := range res {
		res[i] = letters[rand.IntN(len(letters))]
	}
	return string(res)
}
