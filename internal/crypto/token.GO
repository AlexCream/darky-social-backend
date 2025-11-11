package crypto

import(
	"golang.org/x/crypto/bcrypt"
	"math/rand"
)

func CreateToken() string {
	min := 100000
	max := 999999
	num := rand.Intn(max-min+1) + min
	return fmt.Sprintf("%06d", num)
}