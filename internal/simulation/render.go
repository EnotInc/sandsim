package simulation

import (
	"bytes"
	"fmt"
	"time"

	"github.com/enotinc/sandsim/internal/ascii"
	"github.com/enotinc/sandsim/internal/particle"
	"github.com/enotinc/sandsim/internal/render"
)

func (env *Environment) beginRender() {
	ticker := time.NewTicker(time.Duration(env.rate) * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		env.render()
	}
}

func (env *Environment) render() {
	var output bytes.Buffer
	output.WriteString(ascii.Reset)

	env.mu.Lock()
	clone := make([]particle.Particle, env.w*env.h)
	copy(clone, env.grid)
	env.mu.Unlock()

	lines := []string{}
	var line bytes.Buffer

	for i, p := range clone {
		line.WriteString(ascii.ParticleView[p.Type])

		if (i+1)%env.w == 0 {
			lines = append(lines, line.String())
			line.Reset()
		}
	}

	for _, l := range lines {
		output.WriteString(render.Render(l))
	}

	statusBar := render.RenderStatusBar(env.w, ascii.ParticleName[env.spawn_t])
	output.WriteString(statusBar)
	fmt.Print(output.String())

}
