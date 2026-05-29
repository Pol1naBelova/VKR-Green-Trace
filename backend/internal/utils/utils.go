package utils

import "strconv"

func ParseUintQuery(value string) (uint64, error) {
	return strconv.ParseUint(value, 10, 64)
}
