package wordgrid

type point struct{ x, y int }

func (p point) nextPoint(direction WordDirection) point {
	var dx, dy int
	switch direction {
	case WordDirectionLeftRight:
		dx, dy = 1, 0
	case WordDirectionRightLeft:
		dx, dy = -1, 0
	case WordDirectionTopDown:
		dx, dy = 0, 1
	case WordDirectionDownTop:
		dx, dy = 0, -1
	case WordDirectionTopLeftDownRight:
		dx, dy = 1, 1
	case WordDirectionDownRightTopLeft:
		dx, dy = -1, -1
	case WordDirectionDownLeftTopRight:
		dx, dy = 1, -1
	case WordDirectionTopRightDownLeft:
		dx, dy = -1, 1
	}
	return point{x: p.x + dx, y: p.y + dy}
}
