package guardmap

type direction uint8

const (
	directionNone = direction(iota)
	directionUp
	directionDown
	directionLeft
	directionRight
)

func (dir direction) turnRight() direction {
	switch dir {
	case directionUp:
		return directionRight
	case directionDown:
		return directionLeft
	case directionLeft:
		return directionUp
	case directionRight:
		return directionDown
	default:
		panic("turnRight(): meaningless for directionNone")
	}
}
