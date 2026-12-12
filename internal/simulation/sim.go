package simulation

import (
	"time"

	"github.com/enotinc/sandsim/internal/particle"
)

func (env *Environment) beginSim() {
	ticker := time.NewTicker(time.Duration(env.rate) * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		env.mu.Lock()
		env.sim()
		env.mu.Unlock()
	}
}

func (env *Environment) spawn_particle() {
	if env.spawn != particle.NotFill {
		switch env.spawn_t {
		case particle.Eraser:
			env.grid[env.spawn].Type = particle.Empty
		default:
			if env.grid[env.spawn].Type == particle.Empty {
				env.grid[env.spawn].Type = env.spawn_t
			}
		}
	}

}

func (env *Environment) reset_grid() {
	for i := range env.grid {
		env.grid[i].Moved = false
		if env.grid[i].Type != particle.Water {
			env.grid[i].Dir = particle.None
		}
	}
}

func (env *Environment) sim() {
	env.spawn_particle()

	for i := env.size - 1; i >= 0; i -= 1 {
		p := env.grid[i]

		if p.Moved {
			continue
		}

		switch p.Type {
		case particle.Sand:
			env.fall_down(i)
			env.fall_left(i)
			env.fall_right(i)

			env.sink_down(i)
			env.sink_left(i)
			env.sink_right(i)

		case particle.Water:
			env.fall_down(i)
			env.fall_left(i)
			env.fall_right(i)

			env.slide_sideways(i)
		}
	}

	env.reset_grid()
}
