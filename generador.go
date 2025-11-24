package main

import (
	"fmt"
)

type EventGenerator struct {
	mapaCanales  map[int]chan Evento
	numWorkers   int
	LvtScheduler int
}

func NewEventGenerator(mapaCanales map[int]chan Evento, numWorkers int) *EventGenerator {
	return &EventGenerator{
		mapaCanales:  mapaCanales,
		numWorkers:   numWorkers,
		LvtScheduler: 0,
	}
}

func (g *EventGenerator) GenerarEventosExternos(cantidad int) {
	for i := 1; i <= cantidad; i++ {
		workerID := ((i - 1) % g.numWorkers) + 1

		if i > 10 && i%7 == 0 {

			timestampStraggler := g.LvtScheduler - 15

			evento := NuevoEvento(timestampStraggler, "Externo", fmt.Sprintf("STRAGGLER %d", i))
			fmt.Printf("Scheduler: Generando STRAGGLER %d (T=%d) para worker %d [%d unidades en el pasado]\n",
				i, timestampStraggler, workerID, 15)

			g.mapaCanales[workerID] <- evento

			g.LvtScheduler += 10
		} else {
			g.LvtScheduler += 10

			evento := NuevoEvento(g.LvtScheduler, "Externo", fmt.Sprintf("evento externo %d", i))
			fmt.Printf("Scheduler: Generando evento externo %d (T=%d) para worker %d\n",
				i, g.LvtScheduler, workerID)

			g.mapaCanales[workerID] <- evento
		}
	}
}
