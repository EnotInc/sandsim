package simulation

import (
	"time"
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

func (env *Environment) spawn_piece() {
	if env.spawn != NotFill {
		switch env.spawn_t {
		case eraser:
			env.grid[env.spawn].t = empty
		default:
			if env.grid[env.spawn].t == empty {
				env.grid[env.spawn].t = env.spawn_t
			}
		}
	}

}

func (env *Environment) reset_grid() {
	for i := range env.grid {
		env.grid[i].moved = false
		if env.grid[i].t != water {
			env.grid[i].dir = none
		}
	}
}

func (env *Environment) sim() {
	env.spawn_piece()

	for i := env.size - 1; i >= 0; i -= 1 {
		p := env.grid[i]

		if p.moved {
			continue
		}

		switch p.t {
		case sand:
			env.fall_down(i)
			env.fall_left(i)
			env.fall_right(i)

			env.sink_down(i)
			env.sink_left(i)
			env.sink_right(i)

		case water:
			env.fall_down(i)
			env.fall_left(i)
			env.fall_right(i)

			env.slide_sideways(i)
		}
	}

	env.reset_grid()
}
