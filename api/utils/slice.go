package slice

import (
	"fmt"
	"strings"
)

type WithString interface {
	ToString() string
}

func SliceToString(slice []string) string {
	builder := strings.Builder{}
	builder.WriteRune('[')
	for i, v := range slice {
		if i < (len(slice) - 1) {
			builder.WriteString(fmt.Sprintf("%s,", v))
		} else {
			builder.WriteString(v)
		}
	}
	builder.WriteRune(']')
	return builder.String()
}

func Map[T any, U any](s []T, f func(T) U) []U {
	res := []U{}
	for _, value := range s {
		res = append(res, f(value))
	}
	return res
}
