package utils

import "testing"

func TestDefault(t *testing.T) {
	ptr := 1

	testCases := []struct {
		name         string
		value        *int
		defaultValue int
		expected     int
	}{
		{name: "should return the value", value: &ptr, defaultValue: 0, expected: 1},
		{name: "should return the default value", value: nil, defaultValue: 0, expected: 0},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if Default(testCase.value, testCase.defaultValue) != testCase.expected {
				t.Fail()
			}
		})
	}
}
