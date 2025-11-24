import argparse
import subprocess
import json
import matplotlib.pyplot as plt
import os
import time
import sys

NOMBRE_EXE = "simulador.exe"
DIRECTORIO_PADRE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
RUTA_EXE = os.path.join(DIRECTORIO_PADRE, NOMBRE_EXE)

def generar_grafico(ruta_log, worker_count, ruta_imagen):
    datos_workers = {}
    
    try:
        with open(ruta_log, 'r') as f:
            paso_global = 0
            for linea in f:
                try:
                    registro = json.loads(linea)
                    w_id = registro['worker_id']
                    lvt = registro['lvt']
                    tipo = registro['tipo']

                    if w_id not in datos_workers:
                        datos_workers[w_id] = {'pasos': [], 'lvts': [], 'rollbacks_x': [], 'rollbacks_y': []}

                    datos_workers[w_id]['pasos'].append(paso_global)
                    datos_workers[w_id]['lvts'].append(lvt)

                    if tipo == "ROLLBACK_START":
                        datos_workers[w_id]['rollbacks_x'].append(paso_global)
                        datos_workers[w_id]['rollbacks_y'].append(lvt)
                    
                    paso_global += 1
                except: continue
    except FileNotFoundError:
        print(f"  No se pudo leer el log {ruta_log} para graficar.")
        return

    plt.figure(figsize=(12, 6))
    colores = ['blue', 'green', 'orange', 'purple', 'cyan', 'magenta', 'brown', 'gray']
    
    for i, w_id in enumerate(sorted(datos_workers.keys())):
        datos = datos_workers[w_id]
        color = colores[i % len(colores)]
        plt.plot(datos['pasos'], datos['lvts'], label=f'W {w_id}', color=color, alpha=0.7)
        if datos['rollbacks_x']:
            plt.scatter(datos['rollbacks_x'], datos['rollbacks_y'], color='red', marker='x', s=50, zorder=5)

    plt.title(f'Ejecucion con {worker_count} Workers')
    plt.xlabel('Eventos')
    plt.ylabel('LVT')
    plt.legend()
    plt.grid(True, linestyle='--', alpha=0.5)
    plt.savefig(ruta_imagen)
    plt.close()
    print(f"  Grafico guardado: {os.path.basename(ruta_imagen)}")

def main():
    parser = argparse.ArgumentParser(description='Automatizacion de Pruebas de Simulacion')
    parser.add_argument('-wr', '--workers', type=str, required=True, help='Lista de workers separados por coma (ej: 1,2,4,8)')
    parser.add_argument('-e', '--events', type=int, default=100, help='Cantidad de eventos por prueba')
    args = parser.parse_args()

    try:
        lista_workers = [int(x) for x in args.workers.split(',')]
    except ValueError:
        print("Error: El formato de workers debe ser numeros separados por coma (ej: 1,2,4)")
        return

    if not os.path.exists(RUTA_EXE):
        print(f"Error: No se encuentra {NOMBRE_EXE} en la carpeta superior.")
        print("   Compila primero con: go build -o simulador.exe")
        return

    print(f"INICIANDO BATERIA DE PRUEBAS")
    print(f"   Configuracion: Workers={lista_workers}, Eventos={args.events}")
    print("-" * 60)

    resultados_resumen = []
    tiempo_base = None

    for i, num_w in enumerate(lista_workers):
        nombre_log = f"log_{num_w}workers.json"
        ruta_log = os.path.join(os.path.dirname(os.path.abspath(__file__)), nombre_log)
        
        print(f"\n Ejecutando prueba {i+1}/{len(lista_workers)}: {num_w} Workers...")

        start_time = time.time()
        
        try:
            subprocess.run([RUTA_EXE, str(num_w), str(args.events), ruta_log], check=True)
        except subprocess.CalledProcessError as e:
            print(f"Error ejecutando simulacion: {e}")
            continue

        end_time = time.time()
        duracion = end_time - start_time
        
        print(f"  Tiempo: {duracion:.4f} segundos")

        if i == 0:
            tiempo_base = duracion
            speedup = 1.0
        else:
            speedup = tiempo_base / duracion if duracion > 0 else 0

        nombre_img = f"grafico_{num_w}workers.png"
        ruta_img = os.path.join(os.path.dirname(os.path.abspath(__file__)), nombre_img)
        generar_grafico(ruta_log, num_w, ruta_img)

        resultados_resumen.append({
            "workers": num_w,
            "eventos": args.events,
            "tiempo_segundos": round(duracion, 4),
            "speedup": round(speedup, 2),
            "log_file": nombre_log,
            "grafico": nombre_img
        })

    ruta_resumen = os.path.join(os.path.dirname(os.path.abspath(__file__)), "resumen_performance.json")
    with open(ruta_resumen, 'w') as f:
        json.dump(resultados_resumen, f, indent=4)

    print("-" * 60)
    print(f"PRUEBAS FINALIZADAS.")
    print(f"Resumen guardado en: resumen_performance.json")
    print(f"Graficos generados en esta carpeta.")

if __name__ == "__main__":
    main()