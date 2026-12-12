package simulation

import (
	"fmt"
	"os"

	"github.com/enotinc/sandsim/internal/particle"
)

func (env *Environment) beginReadInput() {
	buffer := make([]byte, 64)
	for {
		env.readInput(buffer)
	}
}

func (env *Environment) readInput(buffer []byte) {
	n, err := os.Stdin.Read(buffer)
	if err != nil {
		return
	}

	input := buffer[:n]

	if n == 1 {
		env.mu.Lock()
		switch input[0] {
		case 'q':
			env.quit <- true
		case '1':
			env.spawn_t = particle.Sand
		case '2':
			env.spawn_t = particle.Water
		case '3':
			env.spawn_t = particle.Solid
		case '4':
			env.spawn_t = particle.Eraser
		case 'c':
			env.fillEmpty()
		}
		env.mu.Unlock()

		return
	}

	if n >= 6 && input[0] == '\033' && input[1] == '[' && input[2] == '<' { // mouse
		var button, x, y int
		var releaseChar rune

		_, err := fmt.Sscanf(string(input[3:]), "%d;%d;%d%c", &button, &x, &y, &releaseChar)
		if err != nil {
			return
		}

		// fixing mouse ofset in terminal
		// for some reason starting point is 1:1
		x -= 1
		pos := x + y*env.w
		if pos >= env.w*env.h {
			return
		}

		env.mu.Lock()
		switch releaseChar {
		case 'm':
			env.spawn = particle.NotFill
		default:
			env.spawn = x + y*env.w
		}
		env.mu.Unlock()
	}
}
