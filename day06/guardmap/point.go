package guardmap

import "fmt"

type point struct{ x, y int }

func (p point) nextPoint(d direction) point {
	var dx, dy int
	switch d {
	case directionUp:
		dx, dy = 0, -1
	case directionDown:
		dx, dy = 0, 1
	case directionLeft:
		dx, dy = -1, 0
	case directionRight:
		dx, dy = 1, 0
	default:
		panic("nextPoint(): meaningless for directionNone")
	}
	return point{x: p.x + dx, y: p.y + dy}
}

func (p point) String() string {
	return fmt.Sprintf("%d, %d", p.x, p.y)
}
