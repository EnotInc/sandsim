package particle

const NotFill = -1

type Direction int

const (
	None  Direction = 0
	Left  Direction = -1
	Right Direction = 1
)

type Particle struct {
	Type Type
	Dir  Direction

	Moved bool
}

type Type int

const (
	_ Type = iota

	Empty
	Sand
	Water
	Solid
	Eraser

	PieceAmount
)

var Density = map[Type]int{
	Empty: 0,
	Water: 1,
	Sand:  2,
	Solid: 4,
}
