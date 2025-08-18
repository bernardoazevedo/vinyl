package utils

import "iter"


func IterToSlice(iter iter.Seq[string]) ([]string) {
	slice := []string{}
	for value := range iter {
		slice = append(slice, value)
	}
	return slice
}

func MapToSlice(content map[string]string) ([]string) {
	slice := []string{}
	for key, value := range content {
		pos := key+":"+value
		slice = append(slice, pos)
	}
	return slice
}

func GetKeysAndValues(content map[string]string) ([]string, []string) {
	var keys   []string
	var values []string

	for k, v := range content {
		keys   = append(keys, k)
		values = append(values, v)
	}

	return keys, values
}