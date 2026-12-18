# V-MonitorGo

Agente ligero de monitoreo para Linux escrito en Go (sin dependencias externas) con API HTTP JSON optimizada para dashboards, widgets y monitoreo en tiempo real.

## Instalación rápida

```bash
# Puerto por defecto (:61208)
curl -fsSL https://raw.githubusercontent.com/JessVolet/V-MonitorGo/main/install.sh | sudo bash

# Puerto personalizado
curl -fsSL https://raw.githubusercontent.com/JessVolet/V-MonitorGo/main/install.sh | sudo bash -s -- --port 9090
```

El instalador:
- Clona el repositorio en un directorio temporal (`/tmp`) y lo elimina al terminar.
- Compila el binario `vmonitor-go`.
- Copia el binario a `/usr/local/bin/vmonitor-go` y la configuración a `/etc/vmonitor-go/config.json`.
- Detecta automáticamente el sistema de init (`systemd`, `openrc`, `runit`) para crear, habilitar e iniciar el servicio. Si no detecta ninguno, deja todo instalado para ejecución manual.
- Si detecta una instalación previa de `dotfiles-glances` (`/etc/systemd/system/glances-api.service` o `/opt/dotfiles-glances`), la detiene, deshabilita y elimina automáticamente antes de iniciar `vmonitor-go`.

## Desinstalación

```bash
sudo vmonitor-go uninstall
```

## Uso local / desarrollo

```bash
# Ejecutar directamente
go run ./cmd/server

# Compilar y ejecutar
go build -o vmonitor-go ./cmd/server
./vmonitor-go

# Correr tests
go test -v ./...
```

## Endpoints HTTP

| Endpoint | Descripción |
|---|---|
| `GET /api/health` | Estado rápido (`status`, `version`, `updated_at`) |
| `GET /api/static` | Datos estáticos (`hostname`, `os`, `kernel`, `cpu_model`, `hardware`) |
| `GET /api/overview` | Vista ligera (`uptime`, `cpu` + `temperature_c`, `memory`, `root_disk`, `alerts_count`) |
| `GET /api/storage` | Discos, puntos de montaje y subvolúmenes Btrfs |
| `GET /api/storage/top` | Carpetas con más espacio en disco (`?path=/&limit=10`) |
| `GET /api/network` | Interfaces físicas con `rx_bps`/`tx_bps`, `gateway` e IPs (`?all=true` incluye virtuales) |
| `GET /api/containers` | Contenedores Docker/Podman con CPU, memoria y `exited_at` |
| `GET /api/containers/{id}` | Un solo contenedor por ID o nombre (`?size=true` agrega `disk_rw_bytes` y `disk_virtual_bytes`) |
| `GET /api/processes` | Procesos con mayor uso de CPU y RAM (`?limit=10`) |
| `GET /api/alerts` | Alertas activas con severidad, mensaje, valor y umbral |
| `GET /api/all` | Snapshot completo |

## Configuración

Se carga desde `/etc/vmonitor-go/config.json` (o `./config.json` si se ejecuta localmente):

```json
{
	"interval_s": 5,
	"containers_interval_s": 5,
	"storage_interval_s": 30,
	"static_interval_s": 7200,
	"http_port": ":61208",
	"bin_rute": "/usr/local/bin/vmonitor-go",
	"service_rute": "/etc/systemd/system/vmonitor-go.service",
	"umbrals": {
		"cpu_max": 85.0,
		"ram_max": 20.0,
		"disk_max": 90.0
	}
}
```
