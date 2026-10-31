package wordgrid

type Word []byte

type WordDirection int

const (
	WordDirectionLeftRight = iota + 1
	WordDirectionRightLeft
	WordDirectionTopDown
	WordDirectionDownTop
	WordDirectionTopLeftDownRight
	WordDirectionDownRightTopLeft
	WordDirectionDownLeftTopRight
	WordDirectionTopRightDownLeft
)
