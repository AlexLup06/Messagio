package verificationCode

import (
	"crypto/rand"
	"math/big"
)

func CreateCodes(length int) (string, error) {
	code := ""
	for i := 0; i < length; i++ {
		value, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		code += value.String()
	}

	return code, nil
}
