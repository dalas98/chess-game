# Chess Game

A command-line chess game implemented in Go. Play chess directly in your terminal with a text-based interface.

## Requirements

- Go 1.25.2 or higher

## How to Run

1. **Clone the repository:**
   ```bash
   git clone https://github.com/dalas98/chess-game.git
   cd chess-game
   ```

2. **Run the game:**
   ```bash
   go run main.go
   ```

## How to Play

### Starting the Game

When you run the game, you'll see the chess board displayed with piece notation:
- `W` = White pieces
- `B` = Black pieces
- `P` = Pawn, `R` = Rook, `N` = Knight, `B` = Bishop, `Q` = Queen, `K` = King

### Making Moves

1. The game starts with White's turn
2. Input your move using chess notation: `[from] [to]`
   - Example: `e2 e4` (moves piece from e2 to e4)
3. Press Enter to submit your move

### Chess Notation

- Columns: `a` through `h` (left to right)
- Rows: `1` through `8` (bottom to top for White)
- Example positions: `e2`, `d7`, `a1`, `h8`

### Game Rules

- Players alternate turns (White goes first)
- Pieces must follow standard chess movement rules:
  - **Pawn**: Moves forward one square, two squares on first move, captures diagonally
  - **Rook**: Moves horizontally or vertically any number of squares
  - **Knight**: Moves in an L-shape (2+1 squares)
  - **Bishop**: Moves diagonally any number of squares
  - **Queen**: Moves horizontally, vertically, or diagonally any number of squares
  - **King**: Moves one square in any direction
- Pieces cannot jump over other pieces (except Knights)
- You cannot capture your own pieces
- The game ends when a King is captured

### Exiting the Game

Type `exit` and press Enter to quit the game at any time.

### Example Game Session

```
CHESS ON COMMANDLINE
Input Format: destination (example: e2 e4)
Type 'exit' for close the program

   a  b  c  d  e  f  g  h
  ------------------------
8|BR BN BB BQ BK BB BN BR |8
7|BP BP BP BP BP BP BP BP |7
6| .  .  .  .  .  .  .  . |6
5| .  .  .  .  .  .  .  . |5
4| .  .  .  .  .  .  .  . |4
3| .  .  .  .  .  .  .  . |3
2|WP WP WP WP WP WP WP WP |2
1|WR WN WB WQ WK WB WN WR |1
  ------------------------
   a  b  c  d  e  f  g  h

Turn White. Input your move: e2 e4
Turn Black. Input your move: e7 e5
...
```

## How to Run Tests

The project includes a comprehensive test suite covering all piece movements and game mechanics.

### Run All Tests

```bash
go test ./game -v
```

### Run Specific Test

```bash
go test ./game -v -run TestPawnMovement
```

### Run Tests Without Verbose Output

```bash
go test ./game
```

### Test Coverage

The test suite includes:
- Board initialization
- Pawn movement (single, double, capture)
- Knight movement
- Rook movement
- Bishop movement
- Queen movement
- King movement
- Capture mechanics
- Invalid move detection
- Turn validation
- Win condition
- Edge cases (blocked paths, invalid coordinates, empty squares)

## Development

### Running Without Building

You can run the game directly without creating a binary:

```bash
go run main.go
```

### Building the Project

```bash
go build
```

This creates an executable binary named `chess-game` (or `chess-game.exe` on Windows).

### Running the Binary

```bash
./chess-game
```

## Module Information

- **Module Name**: `dalas98/chess-game`
- **Go Version**: 1.25.2

## License

This is an educational project.
