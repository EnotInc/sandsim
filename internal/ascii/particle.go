package ascii

import (
	"github.com/enotinc/sandsim/internal/particle"
)

const (
	EMPTY = ' '
	SAND  = '*'
	WATER = '@'
	SOLID = '#'
)

var ParticleView = map[particle.Type]string{
	particle.Empty: string(EMPTY),
	particle.Sand:  string(SAND),
	particle.Water: string(WATER),
	particle.Solid: string(SOLID),
}

var ParticleName = map[particle.Type]string{
	particle.Empty:  "empty",
	particle.Eraser: "eraser",
	particle.Sand:   "sand",
	particle.Water:  "water",
	particle.Solid:  "solid",
}

var ParticleColor = map[particle.Type]string{
	particle.Empty:  "",
	particle.Eraser: "",
	particle.Sand:   Yellow,
	particle.Water:  Blue,
	particle.Solid:  Black,
}

var ViewToColor = map[byte]string{
	EMPTY: "",
	SAND:  Yellow,
	WATER: Blue,
	SOLID: Black,
}
