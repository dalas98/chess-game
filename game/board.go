package game

import (
	"errors"
	"fmt"
	"math"
)

const BoardSize = 8

type Board struct {
	Grid [BoardSize][BoardSize]*Piece
}

func NewBoard() *Board {
	b := &Board{}

	setupRow := func(row int, color Color) {
		types := []PieceType{Rook, Knight, Bishop, Queen, King, Bishop, Knight, Rook}
		for col, t := range types {
			b.Grid[row][col] = &Piece{Type: t, Color: color}
		}
	}

	setupRow(0, Black)
	setupRow(7, White)

	for i := 0; i < BoardSize; i++ {
		b.Grid[1][i] = &Piece{Type: Pawn, Color: Black}
		b.Grid[6][i] = &Piece{Type: Pawn, Color: White}
	}

	return b
}

func (b *Board) Display() {
	fmt.Println("   a  b  c  d  e  f  g  h")
	fmt.Println("  ------------------------")
	for r := 0; r < BoardSize; r++ {
		fmt.Printf("%d|", 8-r)
		for c := 0; c < BoardSize; c++ {
			p := b.Grid[r][c]
			if p == nil {
				fmt.Print(" . ")
			} else {
				fmt.Printf("%s ", p.String())
			}
		}
		fmt.Printf("|%d\n", 8-r)
	}
	fmt.Println("  ------------------------")
	fmt.Println("   a  b  c  d  e  f  g  h")
}

func (b *Board) MovePiece(start, end string, turn Color) (bool, error) {
	r1, c1, err := parseCoordinate(start)
	if err != nil {
		return false, err
	}
	r2, c2, err := parseCoordinate(end)
	if err != nil {
		return false, err
	}

	piece := b.Grid[r1][c1]

	if piece == nil {
		return false, errors.New("there is no pawns in the starting position")
	}
	if piece.Color != turn {
		return false, errors.New("it's not your turn")
	}
	if r1 == r2 && c1 == c2 {
		return false, errors.New("destination position is the same as origin")
	}

	target := b.Grid[r2][c2]
	if target != nil && target.Color == piece.Color {
		return false, errors.New("can't eat your own pieces")
	}

	if !b.isValidMove(piece, r1, c1, r2, c2) {
		return false, errors.New("illegal move for that pawn")
	}

	gameWon := false
	if target != nil && target.Type == King {
		gameWon = true
	}

	b.Grid[r2][c2] = piece
	b.Grid[r1][c1] = nil

	return gameWon, nil
}

func (b *Board) isValidMove(p *Piece, r1, c1, r2, c2 int) bool {
	dx := int(math.Abs(float64(r2 - r1)))
	dy := int(math.Abs(float64(c2 - c1)))

	switch p.Type {
	case Pawn:
		direction := -1
		startRow := 6
		if p.Color == Black {
			direction = 1
			startRow = 1
		}

		if c1 == c2 && r2 == r1+direction && b.Grid[r2][c2] == nil {
			return true
		}

		if c1 == c2 && r1 == startRow && r2 == r1+(2*direction) && b.Grid[r2][c2] == nil && b.Grid[r1+direction][c1] == nil {
			return true
		}
		if dy == 1 && r2 == r1+direction && b.Grid[r2][c2] != nil && b.Grid[r2][c2].Color != p.Color {
			return true
		}
		return false

	case Rook:
		if r1 != r2 && c1 != c2 {
			return false
		}
		return b.isPathClear(r1, c1, r2, c2)

	case Bishop:
		if dx != dy {
			return false
		}
		return b.isPathClear(r1, c1, r2, c2)

	case Queen:
		if dx != dy && r1 != r2 && c1 != c2 {
			return false
		}
		return b.isPathClear(r1, c1, r2, c2)

	case Knight:
		return (dx == 2 && dy == 1) || (dx == 1 && dy == 2)

	case King:
		return dx <= 1 && dy <= 1
	}
	return false
}

func (b *Board) isPathClear(r1, c1, r2, c2 int) bool {
	dr := sign(r2 - r1)
	dc := sign(c2 - c1)

	r, c := r1+dr, c1+dc
	for r != r2 || c != c2 {
		if b.Grid[r][c] != nil {
			return false
		}
		r += dr
		c += dc
	}
	return true
}

func sign(x int) int {
	if x > 0 {
		return 1
	}
	if x < 0 {
		return -1
	}
	return 0
}

func parseCoordinate(coord string) (int, int, error) {
	if len(coord) != 2 {
		return 0, 0, errors.New("wrong coordinate format (example: e2)")
	}
	col := int(coord[0])
	rowChar := coord[1]

	if col < 'a' || col > 'h' {
		return 0, 0, errors.New("column must be a~h")
	}

	if rowChar < '1' || rowChar > '8' {
		return 0, 0, errors.New("row mus be 1~8")
	}

	c := col - 'a'
	r := 8 - int(rowChar-'0')

	return r, c, nil
}
