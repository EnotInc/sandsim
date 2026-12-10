package simulation

func (env *Environment) move(from int, to int) {
	env.grid[to].t = env.grid[from].t
	env.grid[to].moved = true
	env.grid[from].t = empty
	env.grid[from].moved = false
}

func (env *Environment) fall_down(from int) {
	to := from + env.w
	if to >= env.size {
		return
	}

	if env.grid[to].moved {
		return
	}

	if env.grid[to].t == empty {
		env.move(from, to)
		return
	}
}

func (env *Environment) fall_left(from int) {
	to := from + env.w - 1
	if to >= env.size || to < 0 {
		return
	}

	if env.grid[to].moved {
		return
	}

	if (to+1)%env.w != 0 && env.grid[to].t == empty {
		env.move(from, to)
	}
}

func (env *Environment) fall_right(from int) {
	to := from + env.w + 1
	if (to+1) >= env.size || to < 0 {
		return
	}

	if env.grid[to].moved {
		return
	}

	if to%env.w != 0 && env.grid[to].t == empty {
		env.move(from, to)
	}
}

func (env *Environment) slide_sideways(from int) {
	pfrom := env.grid[from]
	if pfrom.dir == none {
		pfrom.dir = left
	}

	to := from + int(pfrom.dir)

	if (to >= env.size || to < 0) ||
		(pfrom.dir == left && (to+1)%env.w == 0) ||
		(pfrom.dir == right && to%env.w == 0) ||
		(env.grid[to].t != empty) {

		// changing direction if we colided with something
		pfrom.dir *= -1
		to = from + int(pfrom.dir)
	}

	if env.grid[to].moved {
		return
	}

	if env.grid[to].t == empty {
		env.move(from, to)
		env.grid[to].dir = pfrom.dir
	}
}
