package ternary

func If[T any](cond bool, trueVal, falseVal T) T {
	if cond {
		return trueVal
	}
	return falseVal
}

// Or Возвращает первое не пустое значение
func Or[T any](vals ...T) T {
	for _, val := range vals {
		switch value := any(val).(type) {
		case *string:
			if value != nil && *value != "" {
				return val
			}
		case string:
			if value != "" {
				return val
			}
		}
	}
	// Возвращаем zero value для T, если ничего не найдено.
	var zero T
	return zero
}
