package nomorurut

import (
	"fmt"
	"strconv"
	"strings"
)

// Format returns the display form of a sequence number: minimum four digits,
// while five-digit (and larger) values are preserved without truncation.
func Format(n int) string {
	return fmt.Sprintf("%04d", n)
}

// Parse normalizes manual input such as "1" or "0001" into an integer.
func Parse(raw string) (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v < 1 {
		return 0, fmt.Errorf("nomor urut tidak valid")
	}
	return v, nil
}
