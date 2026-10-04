package instructions

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

func SumMuls(reader io.Reader, scanDoDonts bool) (int, error) {
	scanner := bufio.NewScanner(reader)
	enableMul := true
	sum := 0

	var instrRe *regexp.Regexp
	if scanDoDonts {
		instrRe = regexp.MustCompile(`do\(\)|don't\(\)|mul\((\d{1,3}),(\d{1,3})\)`)
	} else {
		instrRe = regexp.MustCompile(`mul\((\d{1,3}),(\d{1,3})\)`)
	}

	for scanner.Scan() {
		line := scanner.Text()

		for _, match := range instrRe.FindAllStringSubmatch(line, -1) {
			m := match[0]
			switch {
			case strings.HasPrefix(m, "do("):
				enableMul = true

			case strings.HasPrefix(m, "don't("):
				enableMul = false

			case strings.HasPrefix(m, "mul("):
				if enableMul {
					left, _ := strconv.Atoi(match[1])
					right, _ := strconv.Atoi(match[2])
					sum += left * right
				}

			default:
				panic(fmt.Sprintf("Unknown instruction: %v", m))
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return -1, err
	}

	return sum, nil
}
