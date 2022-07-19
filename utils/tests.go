// This file contains some functions to simplify test code,
// which is as fundamental as main code in my opinions.
package utils

import (
	"testing"
)

func AssertEq[T comparable](t *testing.T, expected, actual T) {
	if expected != actual {
		t.FailNow()
	}
}

func AssertNoError(t *testing.T, err error) {
	if err != nil {
		t.FailNow()
	}
}

func AssertNotNull[T any, P *T](t *testing.T, element P) {
    if element == nil {
        t.FailNow()
    }
}
