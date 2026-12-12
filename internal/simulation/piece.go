package simulation

const NotFill = -1

type direction int

const (
	none  direction = 0
	left  direction = -1
	right direction = 1
)

type piece struct {
	t   piece_t
	dir direction

	moved bool
}

type piece_t int

const (
	_ piece_t = iota

	empty
	sand
	water
	solid
	eraser

	pieceAmount
)

var pieceView = map[piece_t]string{
	empty: " ",
	sand:  "*",
	water: "@",
	solid: "#",
}

var pieceName = map[piece_t]string{
	empty:  "empty",
	solid:  "solid",
	sand:   "sand",
	water:  "water",
	eraser: "eraser",
}

var density = map[piece_t]int{
	empty: 0,
	water: 1,
	sand:  2,
	solid: 4,
}

// return the symbol of the piece
func (pt *piece_t) Show() string {
	if view, ok := pieceView[*pt]; ok {
		return view
	}

	return ""
}

// return the name of the piece
func (pt *piece_t) String() string {
	if name, ok := pieceName[*pt]; ok {
		return name
	}

	return "unknown"
}

func (env *Environment) nextPiece() {
	env.spawn_t += 1

	if env.spawn_t == pieceAmount {
		env.spawn_t = sand
	}
}
