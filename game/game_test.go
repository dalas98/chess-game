package game

import "testing"

func TestBoardInitialization(t *testing.T) {
	b := NewBoard()
	if b.Grid[0][0] == nil || b.Grid[0][0].Type != Rook {
		t.Errorf("Position a8 must be Black Rook")
	}
	if b.Grid[7][4].Type != King {
		t.Errorf("Position e1 must be White King")
	}
}

func TestPawnMovement(t *testing.T) {
	b := NewBoard()

	// Valid move: e2 to e4
	_, err := b.MovePiece("e2", "e4", White)
	if err != nil {
		t.Errorf("Expected valid move from e2 to e4, got error: %v", err)
	}

	// Invalid move: e7 to e4 (too far)
	_, err = b.MovePiece("e7", "e4", Black)
	if err == nil {
		t.Errorf("Expected invalid move from e7 to e4")
	}

	// Valid capture: Move black pawn d7 to d5, then white e4 captures d5
	_, err = b.MovePiece("d7", "d5", Black)
	if err != nil {
		t.Errorf("Expected valid move from d7 to d5, got error: %v", err)
	}

	_, err = b.MovePiece("e4", "d5", White)
	if err != nil {
		t.Errorf("Expected valid capture from e4 to d5, got error: %v", err)
	}
}

func TestKnightMovement(t *testing.T) {
	b := NewBoard()

	// Valid move: b1 to c3
	_, err := b.MovePiece("b1", "c3", White)
	if err != nil {
		t.Errorf("Expected valid move from b1 to c3")
	}

	// Invalid move: b1 to b3
	_, err = b.MovePiece("b1", "b3", White)
	if err == nil {
		t.Errorf("Expected invalid move from b1 to b3")
	}
}

func TestRookMovement(t *testing.T) {
	b := NewBoard()

	// Clear path for rook
	b.Grid[6][0] = nil // a2
	b.Grid[5][0] = nil // a3

	// Valid move: a1 to a4
	_, err := b.MovePiece("a1", "a4", White)
	if err != nil {
		t.Errorf("Expected valid move from a1 to a4")
	}

	// Invalid move: a4 to b5 (diagonal)
	_, err = b.MovePiece("a4", "b5", White)
	if err == nil {
		t.Errorf("Expected invalid move from a4 to b5")
	}
}

func TestBishopMovement(t *testing.T) {
	b := NewBoard()

	// Clear path for bishop
	b.Grid[6][2] = nil // c2
	b.Grid[6][3] = nil // d2

	// Valid move: c1 to e3
	_, err := b.MovePiece("c1", "e3", White)
	if err != nil {
		t.Errorf("Expected valid move from c1 to e3, got error: %v", err)
	}

	// Invalid move: e3 to e4 (straight)
	_, err = b.MovePiece("e3", "e4", White)
	if err == nil {
		t.Errorf("Expected invalid move from e3 to e4")
	}
}

func TestQueenMovement(t *testing.T) {
	b := NewBoard()

	// Clear path for queen
	b.Grid[6][3] = nil // d2
	b.Grid[5][3] = nil // d3
	b.Grid[4][3] = nil // d4

	// Valid move: d1 to d4
	_, err := b.MovePiece("d1", "d4", White)
	if err != nil {
		t.Errorf("Expected valid move from d1 to d4")
	}

	// Valid move: d4 to g7 (diagonal)
	_, err = b.MovePiece("d4", "g7", White)
	if err != nil {
		t.Errorf("Expected valid move from d4 to g7")
	}

	// Invalid move: g7 to h5
	_, err = b.MovePiece("g7", "h5", White)
	if err == nil {
		t.Errorf("Expected invalid move from g7 to h5")
	}
}

func TestKingMovement(t *testing.T) {
	b := NewBoard()

	// Clear path for king
	b.Grid[6][4] = nil // e2

	// Valid move: e1 to e2
	_, err := b.MovePiece("e1", "e2", White)
	if err != nil {
		t.Errorf("Expected valid move from e1 to e2")
	}

	// Invalid move: e2 to e4
	_, err = b.MovePiece("e2", "e4", White)
	if err == nil {
		t.Errorf("Expected invalid move from e2 to e4")
	}
}

func TestCaptureMove(t *testing.T) {
	b := NewBoard()

	// Move white pawn to e4
	b.MovePiece("e2", "e4", White)
	// Move black pawn to d5
	b.MovePiece("d7", "d5", Black)

	// Valid capture: e4 to d5
	_, err := b.MovePiece("e4", "d5", White)
	if err != nil {
		t.Errorf("Expected valid capture from e4 to d5")
	}
}

func TestInvalidTurn(t *testing.T) {
	b := NewBoard()

	// Attempt to move black piece on white's turn
	_, err := b.MovePiece("e7", "e6", White)
	if err == nil {
		t.Errorf("Expected invalid move of black piece on white's turn")
	}
}

func TestSamePositionMove(t *testing.T) {
	b := NewBoard()

	// Attempt to move piece to the same position
	_, err := b.MovePiece("e2", "e2", White)
	if err == nil {
		t.Errorf("Expected invalid move to the same position e2")
	}
}

func TestCaptureOwnPiece(t *testing.T) {
	b := NewBoard()

	// Attempt to capture own piece
	_, err := b.MovePiece("e1", "e2", White)
	if err == nil {
		t.Errorf("Expected invalid move capturing own piece from e1 to e2")
	}
}

func TestIllegalMove(t *testing.T) {
	b := NewBoard()

	// Attempt illegal move for pawn: e2 to e5
	_, err := b.MovePiece("e2", "e5", White)
	if err == nil {
		t.Errorf("Expected illegal move for pawn from e2 to e5")
	}
}

func TestGameWin(t *testing.T) {
	b := NewBoard()

	// Place white pawn at d7 to capture black king at e8
	b.Grid[1][3] = &Piece{Type: Pawn, Color: White} // Place white pawn at d7

	// Move white pawn from d7 to e8 to capture black king (diagonal capture)
	gameWon, err := b.MovePiece("d7", "e8", White)
	if err != nil {
		t.Errorf("Unexpected error when capturing black king: %v", err)
	}
	if !gameWon {
		t.Errorf("Expected game to be won after capturing black king")
	}
}

func TestInvalidCoordinate(t *testing.T) {
	b := NewBoard()

	// Attempt to move piece from invalid coordinate
	_, err := b.MovePiece("z9", "e4", White)
	if err == nil {
		t.Errorf("Expected error for invalid starting coordinate z9")
	}

	// Attempt to move piece to invalid coordinate
	_, err = b.MovePiece("e2", "z9", White)
	if err == nil {
		t.Errorf("Expected error for invalid ending coordinate z9")
	}
}

func TestMoveFromEmptySquare(t *testing.T) {
	b := NewBoard()

	// Attempt to move piece from an empty square
	_, err := b.MovePiece("e4", "e5", White)
	if err == nil {
		t.Errorf("Expected error when moving from an empty square e4")
	}
}

func TestBlockedPath(t *testing.T) {
	b := NewBoard()

	// Attempt to move rook with blocked path: a1 to a4
	_, err := b.MovePiece("a1", "a4", White)
	if err == nil {
		t.Errorf("Expected error when moving rook from a1 to a4 with blocked path")
	}
}

func TestPawnDoubleMoveBlocked(t *testing.T) {
	b := NewBoard()

	// Place a piece directly in front of the pawn
	b.Grid[5][4] = &Piece{Type: Pawn, Color: Black} // e3

	// Attempt to move pawn from e2 to e4 (double move) when blocked
	_, err := b.MovePiece("e2", "e4", White)
	if err == nil {
		t.Errorf("Expected error when moving pawn from e2 to e4 with blocked path")
	}
}

func TestPawnDoubleMoveValid(t *testing.T) {
	b := NewBoard()

	// Attempt to move pawn from e2 to e4 (double move) when path is clear
	_, err := b.MovePiece("e2", "e4", White)
	if err != nil {
		t.Errorf("Expected valid move from e2 to e4 for pawn's double move")
	}
}
