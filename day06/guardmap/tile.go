package guardmap

type tile uint8

const (
	tileNone = tile(iota)
	tileEmpty
	tileObstacle
)
