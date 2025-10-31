# 🚀 MQTT Service Router (Go)

This project is a Golang service designed to connect to an MQTT Broker, subscribe to defined topics, and use a dedicated Router architecture to dispatch incoming messages to the appropriate handlers.

---

## ⚙️ 1. Environment Variables (ENV) Setup

This project relies on Environment Variables (Env) for connecting to the MQTT Broker and setting basic configuration.  
You can define these values either through a `.env` file for development or set them directly in the shell/service manager for production.

### 1.1 Required Variables

| Variable | Example Value | Description |
|-----------|----------------|-------------|
| `CLIENT_ID` | go_router_01 | The unique ID used for the MQTT Client connection. |
| `BROKER_ADDRESS` | 127.0.0.1 | The IP address or hostname of the MQTT Broker. |
| `BROKER_PORT` | 1883 | The port number of the MQTT Broker (must be an integer). |

### 1.2 Development Setup (Using .env file)

Create a file named `.env` in the project's root directory and define the values as follows:

```bash
# .env file
CLIENT_ID=mqtt_router_dev
BROKER_ADDRESS=localhost
BROKER_PORT=1883
```

---

## 💻 2. Getting Started (Running)

### 2.1 Running in Development Mode

When using the `go run` command, the project will automatically load values from the `.env` file.

```bash
go run main.go
```

### 2.2 Running in Production Mode (Binary)

After building the program into a binary file (e.g., `mqtt_service`), you should set the Env variables directly in the shell before execution.

#### Build Step:

```bash
# Creates a binary file named 'mqtt_service'
go build -o mqtt_service . 
```

#### Run Command (Linux/macOS - Bash/Zsh):

Define all variables in a single line before the executable:

```bash
CLIENT_ID=prod_router_1 BROKER_ADDRESS=your.prod.broker.com BROKER_PORT=1883 ./mqtt_service
```

#### Run Command (Windows PowerShell):

Define the environment variables using the `$env:` prefix before executing:

```powershell
$env:CLIENT_ID="prod_router_1"
$env:BROKER_ADDRESS="your.prod.broker.com"
$env:BROKER_PORT="1883"
.\mqtt_service.exe
```

---

## ✉️ 3. Topic Structure and Router Logic

The project uses a Router Logic defined in `MQTTRouter` to dispatch messages based on the following Topic Format:

### Expected Topic Format:  
`resource/action/ID`

| Topic Part | Role | Example Value | Routed To |
|-------------|------|---------------|------------|
| Resource | Identifies the main resource type | default | `routeDefaultAction` |
| Action | Specifies the command/operation | get | `DefaultHandler.GetInfo()` |
| ID | Identifier for the specific entity | device-101 | Passed as an argument to the Handler |

### Router Flow

1. `router.HandleMessage` receives the MQTT message.  
2. It unmarshals the Payload into a Go Interface/Struct.  
3. It calls `router.RouteHandler` which splits the Topic to find the Resource (`default`).  
4. It calls `router.routeDefaultAction` which extracts the ID and calls `h.DefaultHandler.GetInfo(client, deviceID, payload)`.

---

## 📦 4. Dependencies (External Libraries)

- [github.com/eclipse/paho.mqtt.golang](https://github.com/eclipse/paho.mqtt.golang): The primary MQTT Client Library.  
- [github.com/joho/godotenv](https://github.com/joho/godotenv): Used for loading the `.env` file (Development only).
