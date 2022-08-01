package utils

func First[T any, P *T](slice []T, predicate func(P) bool) P {
	for _, element := range slice {
		if predicate(&element) {
			return &element
		}
	}

	return nil
}

func Map[T any, P *T, R any](slice []T, f func(P) R) (res []R) {
	for _, element := range slice {
		res = append(res, f(&element))
	}

	return res
}
