package render

import (
	"bytes"
	"fmt"

	"github.com/enotinc/sandsim/internal/ascii"
)

func Render(line string) string {
	var out bytes.Buffer

	pos := 0
	for pos < len(line) {

		start := pos
		for pos < len(line) && line[pos] == line[start] {
			pos += 1
		}

		color := ascii.ViewToColor[line[start]]
		chunk := fmt.Sprintf("%s%s%s", color, line[start:pos], ascii.Clear)
		out.WriteString(chunk)
	}

	out.WriteString("\n\r")

	return out.String()
}
