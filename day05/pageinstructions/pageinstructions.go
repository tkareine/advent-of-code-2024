package pageinstructions

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

type PageInstructions struct {
	followingPages FollowingPages
	pageUpdates    []PageUpdates
}

func ParsePageInstructions(reader io.Reader) (*PageInstructions, error) {
	followingPages := make(FollowingPages)
	allPageUpdates := make([]PageUpdates, 0)

	scanner := bufio.NewScanner(reader)
	lineNum := 0
	parseOrderingRules := true

	for scanner.Scan() {
		lineNum += 1
		line := strings.TrimSpace(scanner.Text())

		if len(line) == 0 {
			parseOrderingRules = false
			continue
		}

		if parseOrderingRules {
			parts := strings.SplitN(line, "|", 2)
			if len(parts) != 2 {
				return nil, fmt.Errorf("at line %d: invalid page order rule", lineNum)
			}
			earlierPage, err := ParsePage(parts[0])
			if err != nil {
				return nil, fmt.Errorf(`at line %d: invalid earlier page in "%s"`, lineNum, line)
			}
			laterPage, err := ParsePage(parts[1])
			if err != nil {
				return nil, fmt.Errorf(`at line %d: invalid later page in "%s"`, lineNum, line)
			}
			if pgs := followingPages[earlierPage]; pgs != nil {
				followingPages[earlierPage] = append(pgs, laterPage)
			} else {
				pgs := make([]Page, 1)
				pgs[0] = laterPage
				followingPages[earlierPage] = pgs
			}
		} else {
			parts := strings.Split(line, ",")
			pageUpdates := make([]Page, len(parts))
			for idx, part := range parts {
				page, err := ParsePage(part)
				if err != nil {
					return nil, fmt.Errorf(`at line %d: invalid page "%s" in page update "%s"`, lineNum, part, line)
				}
				pageUpdates[idx] = page
			}
			allPageUpdates = append(allPageUpdates, PageUpdates(pageUpdates))
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read failure: %v", err)
	}

	if len(followingPages) == 0 {
		return nil, fmt.Errorf("empty ordering rules")
	}

	if len(allPageUpdates) == 0 {
		return nil, fmt.Errorf("empty page updates")
	}

	return &PageInstructions{followingPages: followingPages, pageUpdates: allPageUpdates}, nil
}

func (i *PageInstructions) PartitionUpdatesByCorrectOrder() ([]PageUpdates, []PageUpdates) {
	correctOrder := make([]PageUpdates, 0)
	incorrectOrder := make([]PageUpdates, 0)
	for _, pageUpdates := range i.pageUpdates {
		if pageUpdates.isInOrder(i.followingPages) {
			correctOrder = append(correctOrder, pageUpdates)
		} else {
			incorrectOrder = append(incorrectOrder, pageUpdates)
		}
	}
	return correctOrder, incorrectOrder
}
