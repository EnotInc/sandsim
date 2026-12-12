package render

import (
	"fmt"
	"strings"

	"github.com/enotinc/sandsim/internal/ascii"
	"github.com/enotinc/sandsim/internal/particle"
)

var _sand = fmt.Sprintf(" 1 %s%s%s ", ascii.ParticleColor[particle.Sand], ascii.ParticleView[particle.Sand], ascii.Clear)
var _water = fmt.Sprintf(" 2 %s%s%s ", ascii.ParticleColor[particle.Water], ascii.ParticleView[particle.Water], ascii.Clear)
var _solid = fmt.Sprintf(" 3 %s%s%s ", ascii.ParticleColor[particle.Solid], ascii.ParticleView[particle.Solid], ascii.Clear)
var _eraser = fmt.Sprintf(" 4. %s ", ascii.Eraser)

func RenderStatusBar(width int, name string) string {
	border := fmt.Sprintf("%s%s%s", ascii.SaveCursor, strings.Repeat("=", width), ascii.RestoreCursor)
	line := fmt.Sprintf("=%s/%s/%s/%s= current: %s ", _sand, _water, _solid, _eraser, name)
	return fmt.Sprintf("%s%s", border, line)
}
