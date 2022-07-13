package utils

import (
	"crypto/sha512"
	"fmt"
)

// Make a sha512 hash of a string, with a certain amount of pass
func MultipassHash(str string, passes int) string {
	bytes := []byte(str)

	for i := 0; i < passes; i++ {
		hasher := sha512.New()
		hasher.Write(bytes)
		bytes = hasher.Sum(nil)
	}

	return fmt.Sprintf("%x", bytes)
}
