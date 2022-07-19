package utils

func First[T any, P *T](slice []T, predicate func (T) bool) P {
    for _, element := range slice {
        if predicate(element) {
            return &element
        }
    }

    return nil
}
