package postgres

import (
	"fmt"
	"strings"
)

func postgresPlaceholders(start int, count int) string {
	placeholders := make([]string, count)
	for index := range count {
		placeholders[index] = fmt.Sprintf("$%d", start+index)
	}
	return strings.Join(placeholders, ",")
}
