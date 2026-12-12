package simulation

import "github.com/enotinc/sandsim/internal/particle"

func (env *Environment) move(from int, to int) {
	env.grid[to].Type = env.grid[from].Type
	env.grid[to].Moved = true
	env.grid[from].Type = particle.Empty
	env.grid[from].Moved = false
}

func (env *Environment) swap(from int, to int) {
	tmp := env.grid[to]

	env.grid[to] = env.grid[from]
	env.grid[from] = tmp

	env.grid[to].Moved = true
	env.grid[from].Moved = false
}

func (env *Environment) fall_down(from int) {
	to := from + env.w
	if to >= env.size {
		return
	}

	if env.grid[to].Moved {
		return
	}

	if env.grid[to].Type == particle.Empty {
		env.move(from, to)
	}
}

func (env *Environment) fall_left(from int) {
	to := from + env.w + int(particle.Left)
	if to >= env.size || to < 0 {
		return
	}

	if env.grid[to].Moved {
		return
	}

	if (to+1)%env.w != 0 && env.grid[to].Type == particle.Empty {
		env.move(from, to)
	}
}

func (env *Environment) fall_right(from int) {
	to := from + env.w + int(particle.Right)
	if (to+1) >= env.size || to < 0 {
		return
	}

	if env.grid[to].Moved {
		return
	}

	if to%env.w != 0 && env.grid[to].Type == particle.Empty {
		env.move(from, to)
	}
}

func (env *Environment) slide_sideways(from int) {
	pfrom := env.grid[from]
	if pfrom.Dir == particle.None {
		pfrom.Dir = particle.Left
	}

	to := from + int(pfrom.Dir)

	if (to >= env.size || to < 0) ||
		(pfrom.Dir == particle.Left && (to+1)%env.w == 0) ||
		(pfrom.Dir == particle.Right && to%env.w == 0) ||
		(env.grid[to].Type != particle.Empty) {

		// changing direction if we colided with something
		pfrom.Dir *= -1
		to = from + int(pfrom.Dir)
	}

	if env.grid[to].Moved {
		return
	}

	if env.grid[to].Type == particle.Empty {
		env.move(from, to)
		env.grid[to].Dir = pfrom.Dir
	}
}

func (env *Environment) sink_down(from int) {
	to := from + env.w
	if to >= env.size {
		return
	}

	if env.grid[to].Moved {
		return
	}

	if particle.Density[env.grid[to].Type] <= particle.Density[env.grid[from].Type] {
		env.swap(from, to)
	}
}

func (env *Environment) sink_left(from int) {
	to := from + env.w + int(particle.Left)
	if to >= env.size || to < 0 {
		return
	}

	if env.grid[to].Moved {
		return
	}

	if (to+1)%env.w != 0 && particle.Density[env.grid[to].Type] <= particle.Density[env.grid[from].Type] {
		env.swap(from, to)
	}
}

func (env *Environment) sink_right(from int) {
	to := from + env.w + int(particle.Right)
	if (to+1) >= env.size || to < 0 {
		return
	}

	if env.grid[to].Moved {
		return
	}

	if to%env.w != 0 && particle.Density[env.grid[to].Type] <= particle.Density[env.grid[from].Type] {
		env.swap(from, to)
	}
}
