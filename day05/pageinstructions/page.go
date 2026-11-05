package pageinstructions

import (
	"strconv"
)

type Page uint32

func ParsePage(str string) (Page, error) {
	n, err := strconv.ParseUint(str, 10, 32)
	if err != nil {
		return 0, err
	}
	return Page(uint32(n)), nil
}
