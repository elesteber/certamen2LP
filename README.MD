# Simulador de Eventos Discretos con Sincronización Optimista

**Certamen 2 - Lenguajes de Programación Universidad de Valparaíso**

Este proyecto implementa un simulador de sistema distribuido multi-hilo en Golang. Utiliza un protocolo de sincronización optimista (Time Warp) para maximizar el paralelismo, permitiendo que los Workers avancen independientemente y corrigiendo violaciones de causalidad mediante mecanismos de Checkpoint y Rollback.

Incluye un suite de herramientas en Python para automatizar pruebas de escalabilidad y generar visualizaciones gráficas (Diagramas Espacio-Tiempo).

## Integrantes

- **Martin Vasquez**
- **Lester Gonzalez**

---

## Estructura del Proyecto

```
PRUEBA3/
├── pruebas/
│   └── visualizador.py     # Script Python para análisis y visualización
├── estructuras.go           # Definición de tipos de datos (Evento, Checkpoint, LogRegistro)
├── generador.go            # Generador de eventos externos y stragglers
├── go.mod                  # Módulo Go
├── main.go                 # Punto de entrada del simulador
├── simulacion_log.json     # Log JSON generado por cada ejecución
├── simulador.exe           # Ejecutable compilado
└── worker.go               # Lógica de procesamiento de workers con rollback
```

---

## Guía de Instalación y Ejecución

### 1. Prerrequisitos

- **Go** (versión 1.20 o superior)
- **Python** (versión 3.8 o superior)
- **matplotlib** (para generación de gráficos)

### 2. Compilación del Simulador (Go)

Abre una terminal en la carpeta raíz del proyecto y ejecuta:

```bash
go build -o simulador.exe
```

Esto generará el archivo binario `simulador.exe`.

### 3. Instalación de Dependencias Python

Para generar los gráficos, instala matplotlib:

```bash
pip install matplotlib
```

O si prefieres usar un entorno virtual:

```bash
python -m venv venv
.\venv\Scripts\activate  # En Windows
pip install matplotlib
```

---

## Manual de Uso

### A. Ejecución Manual (Simulador Go)

Puedes ejecutar el simulador directamente para ver el log en tiempo real y generar un archivo JSON específico.

#### Sintaxis:

```bash
.\simulador.exe [NUM_WORKERS] [NUM_EVENTOS] [NOMBRE_ARCHIVO_LOG]
```

#### Ejemplos:

```bash
# Ejecutar con valores por defecto (2 workers, 100 eventos)
.\simulador.exe

# Ejecutar con 4 workers y 500 eventos
.\simulador.exe 4 500

# Guardar el resultado en un archivo específico
.\simulador.exe 8 1000 resultados_8w.json
```

#### Salida Esperada:

```
--- Iniciando simulacion ---
MODO: 2 Workers | 100 Eventos | Salida: simulacion_log.json

worker 1 iniciado con LVT=0
worker 2 iniciado con LVT=0
Scheduler: Generando evento externo 1 (T=10) para worker 1
...
worker 2: STRAGGLER detectado! t=115 < LVT 135 - iniciando ROLLBACK
Worker 2: restaurando checkpoint (LVT=95)
Worker 2: ROLLBACK completado (LVT=115)
...

--- Programa finalizado ---
Tiempo Total: 1.234s
Velocidad: 81.00 eventos/seg
```

---

### B. Análisis Automático y Visualización (Python)

Utiliza el script `visualizador.py` para realizar el **Análisis de Escalabilidad**. Este script:

- Ejecuta el simulador múltiples veces con diferentes configuraciones
- Mide el tiempo de ejecución
- Calcula el **Speedup** y **Eficiencia**
- Genera **gráficos** automáticamente

#### Sintaxis:

```bash
python visualizador.py -wr [LISTA_WORKERS] -e [EVENTOS_POR_PRUEBA]
```

#### Ejemplos:

```bash
# Prueba rápida con 2 workers
python visualizador.py -wr 2 -e 50

# Análisis de escalabilidad (2, 4, 8 workers)
python visualizador.py -wr 2,4,8 -e 100

# Análisis completo (1, 2, 4, 8 workers con 500 eventos)
python visualizador.py -wr 1,2,4,8 -e 500
```

#### Resultados Generados:

- `grafico_Xworkers.png`: Diagramas de espacio-tiempo mostrando la evolución del LVT y los Rollbacks
- `log_Xworkers.json`: Archivos de log JSON para cada configuración
- `resumen_performance.json`: Tabla con tiempos, speedup y eficiencia

#### Salida del Visualizador:

```
INICIANDO BATERIA DE PRUEBAS
   Configuracion: Workers=[2, 4, 8], Eventos=100
------------------------------------------------------------

 Ejecutando prueba 1/3: 2 Workers...
  Tiempo: 1.2340 segundos
  Grafico guardado: grafico_2workers.png

 Ejecutando prueba 2/3: 4 Workers...
  Tiempo: 0.7890 segundos
  Grafico guardado: grafico_4workers.png

 Ejecutando prueba 3/3: 8 Workers...
  Tiempo: 0.5123 segundos
  Grafico guardado: grafico_8workers.png

------------------------------------------------------------
PRUEBAS FINALIZADAS.
Resumen guardado en: resumen_performance.json
Graficos generados en esta carpeta.
```

---

## Funcionamiento del Sistema

### Arquitectura General

El simulador implementa un sistema de **sincronización optimista** con las siguientes componentes:

```
┌──────────────────────────────────────────────────────────┐
│                    Main (Scheduler)                       │
│  - Genera eventos en orden creciente (T=10, 20, 30...)  │
│  - Genera stragglers intencionalmente (cada 7 eventos)   │
└────────────┬─────────────────────────┬───────────────────┘
             │                         │
             ↓                         ↓
    ┌────────────────┐        ┌────────────────┐
    │   Worker 1     │        │   Worker 2     │
    │  LVT propio    │        │  LVT propio    │
    │  Checkpoints   │        │  Checkpoints   │
    │  Historial     │        │  Historial     │
    └────────────────┘        └────────────────┘
             │                         │
             └─────────┬───────────────┘
                       ↓
              ┌─────────────────┐
              │  Logger (JSON)  │
              │  Canal seguro   │
              └─────────────────┘
```

### 1. Sincronización Optimista

Los Workers procesan eventos **tan pronto como llegan**, asumiendo que no hay eventos anteriores pendientes (optimismo).

- **LVT (Local Virtual Time)**: Cada worker mantiene su propio reloj lógico
- **Stragglers**: Se detectan cuando llega un evento externo con `Timestamp < LVT` (violación de causalidad)

### 2. Mecanismo de Checkpoint

**¿Cuándo?** Se realiza un checkpoint **antes de procesar cualquier evento externo**.

**¿Qué se guarda?**
```go
type Checkpoint struct {
    LvtGuardado    int    // Valor del LVT en ese momento
    EstadoGuardado string // Descripción del estado
}
```

Los checkpoints se almacenan en una lista en memoria (`logCheckpoints`) para permitir restauración rápida.

### 3. Lógica de Rollback

Cuando se detecta un straggler, el Worker entra en **modo de recuperación**:

1. **Detección**: `if evento.Timestamp < lvt`
2. **Restaurar**: Busca el último checkpoint con `LvtGuardado < evento.Timestamp`
3. **Re-procesar**: Re-ejecuta eventos intermedios (en "cámara rápida")
4. **Continuar**: Procesa el straggler y retoma operación normal

#### Ejemplo de Rollback:

```
Worker con LVT=135 recibe evento T=115 (STRAGGLER)
↓
Busca checkpoint: encuentra LVT=95
↓
Re-procesa eventos entre 95 y 115 (evento T=100)
↓
Procesa el straggler T=115
↓
Continúa normalmente desde LVT=130
```

### 4. Logging Estructurado

Se utiliza un **canal de Go** (`chan LogRegistro`) con una goroutine dedicada para escribir eventos en JSON de forma **concurrente y thread-safe**.

```go
type LogRegistro struct {
    WorkerID  int    `json:"worker_id"`  // ID del worker (0 = Scheduler)
    Tipo      string `json:"tipo"`       // Tipo de evento
    LVT       int    `json:"lvt"`        // Reloj lógico actual
    Timestamp int    `json:"timestamp"`  // Timestamp del evento
    Mensaje   string `json:"mensaje"`    // Descripción
}
```

**Tipos de eventos registrados:**
- `INICIO`: Worker iniciado
- `RECIBIDO_EXTERNO`: Worker recibe evento externo
- `CHECKPOINT`: Checkpoint guardado antes de procesar
- `PROCESAR_EXTERNO`: Procesamiento de evento externo (actualización de LVT)
- `PROCESAR_INTERNO`: Evento interno generado
- `ROLLBACK_START`: Detección de straggler, inicio de rollback
- `ROLLBACK_RESTAURAR`: Restauración de checkpoint
- `ROLLBACK_REPROCESAR`: Re-procesamiento de evento histórico
- `ROLLBACK_END`: Rollback completado

### 5. Generación de Stragglers

Para probar el rollback, el generador crea stragglers intencionalmente:

```go
if i > 10 && i%7 == 0 {  // Cada 7 eventos después del 10º
    timestampStraggler := LvtScheduler - 15  // 15 unidades en el pasado
    // Genera el evento con timestamp "del pasado"
}
```

El Scheduler inserta un evento straggler cada 7 eventos normales (a partir del 10º), distribuyéndolos cíclicamente entre los workers.

---

## Interpretación de Resultados

### Resultados Experimentales

A continuación se presentan los resultados obtenidos en pruebas de escalabilidad con **500 eventos**:

| Workers | Tiempo (s) | Speedup | Eficiencia | Archivos Generados |
|---------|-----------|---------|------------|-------------------|
| 1       | 0.1912    | 1.00    | 100.0%     | `log_1workers.json`, `grafico_1workers.png` |
| 2       | 0.1317    | 1.45    | 72.5%      | `log_2workers.json`, `grafico_2workers.png` |
| 4       | 0.1136    | 1.68    | 42.0%      | `log_4workers.json`, `grafico_4workers.png` |
| 8       | 0.1130    | 1.69    | 21.1%      | `log_8workers.json`, `grafico_8workers.png` |

**Observaciones:**
- El speedup máximo alcanzado es **1.69× con 8 workers** (mejora del 69% respecto a 1 worker)
- La eficiencia disminuye al aumentar workers debido al overhead de sincronización y rollbacks
- Entre 4 y 8 workers el speedup se estanca (~1.68-1.69), indicando saturación por contención de recursos

### Métricas Clave

- **Speedup**: `Tiempo(1 worker) / Tiempo(N workers)`
  - Ideal: Speedup = N (lineal)
  - Real: < N (por overhead de sincronización)

- **Eficiencia**: `(Speedup / N) × 100%`
  - 100% = escalabilidad perfecta
  - < 100% = overhead por coordinación

### Análisis de Gráficos

**Gráfico de Evolución de LVT:**
- Líneas ascendentes = Progreso normal
- Marcas rojas (X) = Rollbacks detectados
- Saltos hacia atrás = Restauración de checkpoint

**Gráfico de Speedup:**
- Línea sólida = Speedup real
- Línea punteada = Speedup ideal (lineal)
- Diferencia = Overhead del sistema

---

## Decisiones de Diseño

### ¿Por qué Sincronización Optimista?

**Ventajas:**
- Máximo paralelismo: workers no se bloquean esperando
- Escalabilidad: agregar workers mejora rendimiento
- Apropiado cuando stragglers son poco frecuentes

**Desventajas:**
- Overhead de checkpoints y rollback
- Memoria adicional para historial
- Complejidad de implementación

### ¿Por qué Tiempo Lógico?

En lugar de usar tiempo real (`time.Now()`), usamos tiempo lógico (contadores):

 **Determinismo**: Resultados reproducibles
 **Velocidad**: Simulación a máxima velocidad de CPU
 **Control**: Generación controlada de stragglers para testing

---

## Conceptos Clave

| Término | Definición |
|---------|------------|
| **LVT** | Local Virtual Time - Reloj lógico de cada worker |
| **Straggler** | Evento que llega "del pasado" (T < LVT) |
| **Checkpoint** | Snapshot del estado para rollback |
| **Rollback** | Retroceso en el tiempo para corregir causalidad |
| **Speedup** | Mejora de rendimiento al agregar workers |
| **Time Warp** | Protocolo de sincronización optimista |

---



## Licencia

Proyecto académico - Universidad de Valparaíso © 2025
