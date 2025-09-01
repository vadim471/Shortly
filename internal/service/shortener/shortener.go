package shortener

// ... код генератора, как в предыдущем шаге ...
import (
	"math/rand"
	"time"
)

const (
	alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
	length   = 8
)

func init() {
	rand.New(rand.NewSource(time.Now().UnixNano()))
}

func GenerateShortCode() string {
	b := make([]byte, length)
	for i := range b {
		b[i] = alphabet[rand.Intn(len(alphabet))]
	}
	return string(b)
}
