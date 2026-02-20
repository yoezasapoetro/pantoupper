# Pantoupper Engine - Windows Device Collector Service

A Windows service that collects device information and exposes it via HTTP API for Android app consumption over local network.

## Features

- **Single-Device Registration**: Register exactly one Android device using its ANDROID_ID and receive a unique API key
- **Static Hardware Data Collection**: CPU, Memory, Disk, OS, and System information
- **Real-time Performance Metrics**: CPU usage, Memory usage, Disk I/O, Process monitoring
- **Protected API Endpoints**: Data endpoints require the API key for authentication (once a device is registered)
- **HTTP/HTTPS Server**: RESTful endpoints for Android app communication, with optional TLS encryption
- **Windows Service Support**: Run as Windows service or console application

## Architecture

```
pantoupper-engine/
├── cmd/               # Service entry point
│   └── main.go        # Windows service implementation
├── internal/
│   ├── collector/
│   │   ├── pdh/       # Real-time data collection (using gopsutil)
│   │   └── wmi/       # Static data collection (using WMI)
│   └── server/        # HTTP server for API endpoints
└── pkg/api/           # Data models and API structures
```

## Prerequisites

- Go 1.25 or higher
- Windows 10/11 or Windows Server 2019/2022
- Administrative privileges (for service installation)

## Installation

### Build from Source

```bash
# Clone the repository
git clone https://github.com/yoezasapoetro/pantoupper-engine.git
cd pantoupper-engine

# Download dependencies
go mod download

# Build the executable
go build -o pantoupper-engine.exe ./cmd
```

### Install as Windows Service

```powershell
# Create the service
sc.exe create PantoupperEngine binPath= "C:\path\to\pantoupper-engine.exe" start= auto

# Start the service
sc.exe start PantoupperEngine

# Stop the service
sc.exe stop PantoupperEngine

# Delete the service
sc.exe delete PantoupperEngine
```

## Usage

### Run as Console Application

```bash
# Run directly (useful for testing and debugging)
./pantoupper-engine.exe
```

The service will start on port 8080 by default.

### Run as Windows Service

After installation, the service will automatically start with Windows.

## API Endpoints

See [IMPLEMENTATION.md](IMPLEMENTATION.md#api-endpoints) for detailed API specifications.

## Android App Integration

See [IMPLEMENTATION.md](IMPLEMENTATION.md#android-app-integration) for complete Android integration details.

### Configuration

See [IMPLEMENTATION.md](IMPLEMENTATION.md#configuration) for configuration options.

## Network Setup

See [IMPLEMENTATION.md](IMPLEMENTATION.md#network-configuration) for network configuration instructions.

## Data Collection

See [IMPLEMENTATION.md](IMPLEMENTATION.md#data-collection-details) for collected data specifications.

## Performance Characteristics

- **Collection Interval**: 1 second (configurable)
- **Memory Footprint**: <50MB
- **CPU Overhead**: <2% during collection
- **API Response Time**: <50ms

## Troubleshooting

### Service Won't Start
1. Check Windows Event Viewer for error details
2. Ensure administrative privileges
3. Verify no other service is using port 8080

### Android Can't Connect
1. Verify firewall rules allow port 8080
2. Check both devices are on same network
3. Test with browser: `http://WINDOWS_IP:8080/api/health`

### No Data Returned
1. Check service logs for WMI/PDH errors
2. Verify user has necessary permissions
3. Test endpoints directly with browser or curl

## Development

### Build for Development
```bash
go build -o pantoupper-engine.exe ./cmd
```

### Build for Production
```bash
go build -ldflags "-H windowsgui" -o pantoupper-engine.exe ./cmd
```

### Run Tests
```bash
go test ./...
```

## Security Considerations

- Service runs with system privileges
- API key authentication protects data endpoints after device registration
- All API keys are stored with file permissions 0600 (owner read/write only)
- TLS/HTTPS can be enabled with the `-tls` flag to encrypt network traffic
- By default, the service listens on all interfaces; consider binding to specific IP if needed
- For production, use TLS and keep the API key confidential

## References

- [gopsutil Documentation](https://github.com/shirou/gopsutil)
- [yusufpapurcu/wmi Documentation](https://github.com/yusufpapurcu/wmi)
- [Windows Service Documentation](https://docs.microsoft.com/en-us/windows/win32/services/services)

## License

MIT License. See [License](LICENSE)

## Contributing

TODO
