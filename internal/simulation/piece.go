package simulation

const NotFill = -1

type piece int

const (
	_ piece = iota

	empty
	sand
	water
	solid
	eraser

	pieceAmount
)

// TODO: move to ascii package
var pieceView = map[piece]string{
	empty: " ",
	sand:  "*",
	water: "@",
	solid: "#",
}

// TODO: move to ascii package
var pieceName = map[piece]string{
	empty:  "empty",
	solid:  "solid",
	sand:   "sand",
	water:  "water",
	eraser: "eraser",
}

// return the symbol of the piece
func (p *piece) Show() string {
	if view, ok := pieceView[*p]; ok {
		return view
	}

	return ""
}

// return the name of the piece
func (p *piece) String() string {
	if name, ok := pieceName[*p]; ok {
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
