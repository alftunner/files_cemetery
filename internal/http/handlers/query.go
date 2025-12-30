package handlers

import (
	"strconv"
)

func parseIntQuery(tempPageSize string) (int, error) {
	intPageSize, err := strconv.Atoi(tempPageSize)
	if err != nil {
		return 0, err
	}
	return intPageSize, nil
}
