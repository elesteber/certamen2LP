package main

import (
	"fmt"
	"sync"
)

func Worker(id int, eventosExternos chan Evento, canalLog chan LogRegistro, wg *sync.WaitGroup) {
	defer wg.Done()

	lvt := 0
	logCheckpoints := make([]Checkpoint, 0)
	historialExternos := make([]Evento, 0)

	enviarLog(canalLog, id, "INICIO", lvt, 0, "Worker iniciado")
	fmt.Printf("worker %d iniciado con LVT=%d\n", id, lvt)

	for evento := range eventosExternos {
		enviarLog(canalLog, id, "RECIBIDO_EXTERNO", lvt, evento.Timestamp, fmt.Sprintf("Recibido evento T=%d", evento.Timestamp))
		fmt.Printf("worker%d: Recibió evento externo (T=%d, LVT=%d)\n", id, evento.Timestamp, lvt)

		if evento.Timestamp >= lvt {
			procesarEventoNormal(id, &lvt, evento, &logCheckpoints, &historialExternos, canalLog)
		} else {
			enviarLog(canalLog, id, "ROLLBACK_START", lvt, evento.Timestamp, "Straggler detectado, iniciando rollback")
			fmt.Printf("worker %d: STRAGGLER detectado! t=%d < LVT %d - iniciando ROLLBACK\n", id, evento.Timestamp, lvt)

			checkpointRestaurado := buscarCheckpoint(logCheckpoints, evento.Timestamp)

			if checkpointRestaurado != nil {
				lvt = checkpointRestaurado.LvtGuardado
				enviarLog(canalLog, id, "ROLLBACK_RESTAURAR", lvt, 0, fmt.Sprintf("Restaurado checkpoint LVT=%d", lvt))
				fmt.Printf("Worker %d: restaurando checkpoint (LVT=%d)\n", id, lvt)
			} else {
				lvt = 0
				enviarLog(canalLog, id, "ROLLBACK_RESTAURAR", 0, 0, "Sin checkpoint, restaurando a 0")
				fmt.Printf("Worker %d: sin checkpoint disponible, restaurando a LVT=0\n", id)
			}

			fmt.Printf("Worker %d: re-procesando eventos entre LVT=%d y T=%d\n", id, lvt, evento.Timestamp)

			for _, eventohistorial := range historialExternos {
				if eventohistorial.Timestamp > lvt && eventohistorial.Timestamp < evento.Timestamp {
					enviarLog(canalLog, id, "ROLLBACK_REPROCESAR", lvt, eventohistorial.Timestamp, "Re-procesando evento histórico")
					fmt.Printf("Worker %d: Re-procesando evento T=%d\n", id, eventohistorial.Timestamp)
					reprocesarEvento(id, &lvt, eventohistorial)
				}
			}

			enviarLog(canalLog, id, "ROLLBACK_END", lvt, evento.Timestamp, "Rollback finalizado, listo para procesar straggler")
			fmt.Printf("Worker %d: ROLLBACK completado (LVT=%d)\n", id, lvt)

			procesarEventoNormal(id, &lvt, evento, &logCheckpoints, &historialExternos, canalLog)
		}
	}

	fmt.Printf("\n--- Resumen Worker %d ---\n", id)
	fmt.Printf("LVT final: %d\n", lvt)
	fmt.Printf("Eventos externos procesados: %d\n", len(historialExternos))
	fmt.Printf("Checkpoints guardados: %d\n", len(logCheckpoints))
}

func procesarEventoNormal(id int, lvt *int, evento Evento, logCheckpoints *[]Checkpoint, historialExternos *[]Evento, canalLog chan LogRegistro) {
	checkpoint := Checkpoint{
		LvtGuardado:    *lvt,
		EstadoGuardado: fmt.Sprintf("Estado antes de procesar T=%d", evento.Timestamp),
	}
	*logCheckpoints = append(*logCheckpoints, checkpoint)

	enviarLog(canalLog, id, "CHECKPOINT", *lvt, 0, "Checkpoint guardado")
	fmt.Printf("Worker %d: Checkpoint guardado (LVT=%d)\n", id, *lvt)

	*historialExternos = append(*historialExternos, evento)

	*lvt = evento.Timestamp
	enviarLog(canalLog, id, "PROCESAR_EXTERNO", *lvt, evento.Timestamp, "LVT actualizado por evento externo")
	fmt.Printf("Worker %d: Procesando evento externo (LVT avanza a %d)\n", id, *lvt)

	numInternos := 2
	for i := 1; i <= numInternos; i++ {
		tiempoInterno := *lvt + (i * 5)
		*lvt = tiempoInterno
		enviarLog(canalLog, id, "PROCESAR_INTERNO", *lvt, 0, "Evento interno generado")
		fmt.Printf("Worker %d: ha generado un evento interno (LVT avanza a %d)\n", id, *lvt)
	}
}

func buscarCheckpoint(logCheckpoints []Checkpoint, timeStraggler int) *Checkpoint {
	var checkpointEncontrado *Checkpoint = nil

	for i := len(logCheckpoints) - 1; i >= 0; i-- {
		if logCheckpoints[i].LvtGuardado < timeStraggler {
			checkpointEncontrado = &logCheckpoints[i]
			break
		}
	}

	return checkpointEncontrado
}

func reprocesarEvento(id int, lvt *int, evento Evento) {
	*lvt = evento.Timestamp

	numInternos := 2
	for i := 1; i <= numInternos; i++ {
		tiempoInterno := *lvt + (i * 5)
		*lvt = tiempoInterno
	}
}

func enviarLog(canal chan LogRegistro, id int, tipo string, lvt int, timestamp int, mensaje string) {
	registro := LogRegistro{
		WorkerID:  id,
		Tipo:      tipo,
		LVT:       lvt,
		Timestamp: timestamp,
		Mensaje:   mensaje,
	}
	canal <- registro
}
