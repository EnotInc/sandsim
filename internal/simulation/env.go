package simulation

import (
	"fmt"
	"os"
	"sync"

	"github.com/enotinc/sandsim/internal/ascii"
	"github.com/enotinc/sandsim/internal/particle"
	"golang.org/x/term"
)

type Environment struct {
	// term window size
	w, h int
	size int

	grid []particle.Particle

	// additional terminal data
	state *term.State
	fdin  int

	// absolute position. Used to spawn a new piece on it
	spawn   int
	spawn_t particle.Type

	// simulation update rate
	rate int

	quit chan bool
	mu   sync.RWMutex
}

func setup() {
	fmt.Print(
		ascii.SaveTerm,
		ascii.HideCursor,
		ascii.EnableMouse,
		ascii.EnableSGR,
	)
}

func reset() {
	fmt.Print(
		ascii.ClearAll,
		ascii.Reset,
		ascii.RestoreTerm,
		ascii.ShowCursor,
		ascii.DisnableMouse,
		ascii.DisnableSGR,
	)
}

func Init() *Environment {
	fdin := int(os.Stdin.Fd())
	fdout := int(os.Stdout.Fd())

	state, err := term.MakeRaw(fdin)
	if err != nil {
		panic(err)
	}

	w, h, err := term.GetSize(fdout)
	if err != nil {
		panic(err)
	}

	env := &Environment{
		w: w,
		h: h,

		size: w * h,

		state: state,
		fdin:  fdin,

		// NOTE: yeah, some kind of magic nuber
		// later this could be moved to some sort of config
		rate: 15,

		spawn:   particle.NotFill,
		spawn_t: particle.Sand,

		quit: make(chan bool),
	}

	setup()

	env.fillEmpty()

	return env
}

func (env *Environment) fillEmpty() {
	size := env.w * env.h
	_empty := make([]particle.Particle, size)
	for i := range size {
		_empty[i].Type = particle.Empty
		_empty[i].Dir = particle.Left
	}

	env.grid = _empty
}

func (env *Environment) exit() {
	term.Restore(env.fdin, env.state)
	reset()
	os.Exit(0)
}

func (env *Environment) Run() {
	go env.beginSim()
	go env.beginRender()
	go env.beginReadInput()

	<-env.quit
	env.exit()
}
