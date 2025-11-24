package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

func main() {
	numWorkers := 2
	cantidadEventos := 100
	nombreArchivo := "simulacion_log.json"

	args := os.Args[1:]

	if len(args) >= 1 {
		w, err := strconv.Atoi(args[0])
		if err == nil && w > 0 {
			numWorkers = w
		} else {
			fmt.Println("Error: El primer argumento (Workers) debe ser un numero entero.")
			return
		}
	}

	if len(args) >= 2 {
		e, err := strconv.Atoi(args[1])
		if err == nil && e > 0 {
			cantidadEventos = e
		} else {
			fmt.Println("Error: El segundo argumento (Eventos) debe ser un numero entero.")
			return
		}
	}

	if len(args) >= 3 {
		nombreArchivo = args[2]
	}

	fmt.Printf("\n--- Iniciando simulacion ---\n")
	fmt.Printf("MODO: %d Workers | %d Eventos | Salida: %s\n", numWorkers, cantidadEventos, nombreArchivo)

	inicio := time.Now()

	archivoLog, err := os.Create(nombreArchivo)
	if err != nil {
		fmt.Println("Error creando archivo:", err)
		return
	}
	defer archivoLog.Close()

	canalLog := make(chan LogRegistro, 1000)

	var wgLog sync.WaitGroup
	wgLog.Add(1)
	go func() {
		defer wgLog.Done()
		encoder := json.NewEncoder(archivoLog)
		for registro := range canalLog {
			encoder.Encode(registro)
		}
	}()

	mapaDeCanales := make(map[int]chan Evento)
	var wg sync.WaitGroup

	for i := 1; i <= numWorkers; i++ {
		canal := make(chan Evento, 100)
		mapaDeCanales[i] = canal
		wg.Add(1)
		go Worker(i, canal, canalLog, &wg)
	}

	gen := NewEventGenerator(mapaDeCanales, numWorkers)
	gen.GenerarEventosExternos(cantidadEventos)

	for _, canal := range mapaDeCanales {
		close(canal)
	}

	wg.Wait()
	close(canalLog)
	wgLog.Wait()

	duracion := time.Since(inicio)

	fmt.Println("\n--- Programa finalizado ---")
	fmt.Printf("Tiempo Total: %s\n", duracion)
	if duracion.Seconds() > 0 {
		fmt.Printf("Velocidad: %.2f eventos/seg\n", float64(cantidadEventos)/duracion.Seconds())
	}
}
