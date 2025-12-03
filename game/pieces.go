package game

import "fmt"

type Color string

const (
	White Color = "White"
	Black Color = "Black"
)

type PieceType string

const (
	Pawn PieceType = "P"
	Rook PieceType = "R"
	Knight PieceType = "N"
	Bishop PieceType = "B"
	Queen PieceType = "Q"
	King PieceType = "K"
)

type Piece struct {
	Type PieceType
	Color Color
}

func (p Piece) String() string {
	c := "W"
	if p.Color == Black {
		c = "B"
	}

	return fmt.Sprintf("%s%s", c, string(p.Type))
}
