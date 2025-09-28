package utils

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
