package utils

// Function that check for ptr nullity, returning `defaultValue` if nil
func Default[T any](value *T, defaultValue T) T {
    if value == nil {
        return defaultValue
    }
    
    return *value
}

// Function that check for slice nullity, returning a empty slice if nil
func DefaultSlice[T any](value []T) []T {
    if value == nil {
        return []T{}
    }

    return value
}
