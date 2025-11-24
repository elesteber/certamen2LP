package main

type Evento struct {
	Timestamp int
	Tipo      string
	Data      string
}

type Checkpoint struct {
	LvtGuardado    int
	EstadoGuardado string
}

func NuevoEvento(timestamp int, tipo string, data string) Evento {
	return Evento{
		Timestamp: timestamp,
		Tipo:      tipo,
		Data:      data,
	}
}

type LogRegistro struct {
	WorkerID  int    `json:"worker_id"`
	Tipo      string `json:"tipo"`
	LVT       int    `json:"lvt"`
	Timestamp int    `json:"timestamp"`
	Mensaje   string `json:"mensaje"`
}
