package types

const (
	SIZE_BOARD = 9
)

type PositionStatus int

const (
	P_EMPTY PositionStatus = iota
	P_1
	P_2
)

type BoardStatus int

const (
	WAITING_P1 = iota
	WAITING_P2
	CLOSED
)

type GameStatus int

const (
	P1_WIN = iota
	P2_WIN
	TIE
	OPEN
)
