# Implementation Details

## API Endpoints

### POST /register
Registers a new Android device. Must be called exactly once. Subsequent calls return 409 Conflict.

**Request Body:**
```json
{
  "android_id": "string"
}
```

**Response (200 OK):**
```json
{
  "api_key": "string",
  "message": "device registered"
}
```

### GET /health
Health check endpoint (public, no authentication required).

**Response:**
```json
{
  "status": "healthy"
}
```

### GET /api/health
Health check endpoint (public, no authentication required). Returns timestamp.

**Response:**
```json
{
  "success": true,
  "data": {
    "status": "healthy",
    "timestamp": "ISO8601"
  }
}
```

All other endpoints below require the API key in the `X-API-Key` header after a device has been registered. If no device is registered yet, these endpoints are accessible without authentication.

### GET /api/static
Returns static hardware information (fetched on-demand from WMI).

**Response:**
```json
{
  "success": true,
  "data": {
    "processors": [...],
    "memory": {...},
    "disks": [...],
    "os": {...},
    "system": {...}
  }
}
```

### GET /api/realtime/cpu
Returns real-time CPU metrics.

**Response:**
```json
{
  "success": true,
  "data": {
    "timestamp": "2026-02-20T07:00:00Z",
    "cpu": {
      "total_usage_percent": 25.5,
      "per_core_usage": [22.1, 28.3, ...]
    }
  }
}
```

### GET /api/realtime/memory
Returns real-time memory metrics.

**Response:**
```json
{
  "success": true,
  "data": {
    "timestamp": "2026-02-20T07:00:00Z",
    "memory": {
      "available_mbytes": 4096.5,
      "used_percent": 65.2,
      "pages_per_sec": 125.3
    }
  }
}
```

### GET /api/realtime/disk
Returns real-time disk I/O metrics.

**Response:**
```json
{
  "success": true,
  "data": {
    "timestamp": "2026-02-20T07:00:00Z",
    "disk_io": [
      {
        "name": "C:",
        "percent_time": 15.2,
        "read_bytes_sec": 1048576,
        "write_bytes_sec": 524288
      }
    ]
  }
}
```

### GET /api/realtime/network
Returns real-time network metrics.

**Response:**
```json
{
  "success": true,
  "data": {
    "timestamp": "2026-02-20T07:00:00Z",
    "network": {
      "total_packets_sec": 1523.5,
      "interfaces": [
        {
          "name": "Ethernet",
          "packets_sec": 1250.3,
          "bytes_sent_sec": 1048576,
          "bytes_recv_sec": 2097152
        }
      ]
    }
  }
}
```

### GET /api/realtime/processes
Returns top processes by resource usage.

**Response:**
```json
{
  "success": true,
  "data": {
    "timestamp": "2026-02-20T07:00:00Z",
    "processes": [
      {
        "name": "chrome",
        "pid": 1234,
        "cpu_percent": 12.5,
        "working_set_bytes": 209715200,
        "disk_io_bytes_sec": 1048576
      }
    ]
  }
}
```

## Android App Integration

### Registration Flow

1. First, register the device to obtain an API key:

```kotlin
interface RegistrationApi {
    @POST("register")
    suspend fun registerDevice(@Body body: RegisterRequest): Response<RegisterResponse>
}

data class RegisterRequest(val android_id: String)
data class RegisterResponse(val api_key: String, val message: String)

// Call registration
val registrationApi = Retrofit.Builder()
    .baseUrl("http://YOUR_WINDOWS_IP:8080")
    .build()
    .create(RegistrationApi::class.java)

val response = registrationApi.registerDevice(RegisterRequest(android_id = Build.ID))
if (response.isSuccessful) {
    val apiKey = response.body()?.api_key
    // Store the API key securely for subsequent requests
}
```

2. Use the API key in the `X-API-Key` header for all protected endpoints:

```kotlin
val apiKey = "YOUR_API_KEY" // obtained from registration

val authInterceptor = Interceptor { chain ->
    val request = chain.request().newBuilder()
        .addHeader("X-API-Key", apiKey)
        .build()
    chain.proceed(request)
}

val retrofit = Retrofit.Builder()
    .baseUrl("http://YOUR_WINDOWS_IP:8080")
    .addInterceptor(authInterceptor)
    .build()
```

### Data API

```kotlin
interface PantoupperApi {
    @GET("api/general")
    suspend fun getStaticData(): Response<ApiResponse<StaticData>>
    
    @GET("api/realtime/cpu")
    suspend fun getCPUData(): Response<ApiResponse<CPUResponse>>
    
    @GET("api/realtime/memory")
    suspend fun getMemoryData(): Response<ApiResponse<MemoryResponse>>
    
    @GET("api/realtime/disk")
    suspend fun getDiskData(): Response<ApiResponse<DiskResponse>>
    
    @GET("api/realtime/network")
    suspend fun getNetworkData(): Response<ApiResponse<NetworkResponse>>
    
    @GET("api/realtime/processes")
    suspend fun getProcessesData(): Response<ApiResponse<ProcessesResponse>>
}

// Usage
val api = retrofit.create(PantoupperApi::class.java)

// Get static data once
val staticData = api.getStaticData()

// Get real-time metrics individually (poll as needed)
val cpuData = api.getCPUData()
val memoryData = api.getMemoryData()
val diskData = api.getDiskData()
val processData = api.getProcessesData()
```

### Notes

- The `X-API-Key` header is **required** for all `/api/*` endpoints after a device is registered.
- Health endpoints `/health` are public and do not require authentication.
- Registration can only be performed once; subsequent attempts will return HTTP 409 Conflict.
- If TLS is enabled, use `https://` in the base URL and configure your client to trust the self-signed certificate (or disable certificate validation for testing).

## Configuration

The service can be configured via command-line flags:

- `-port` (string, default "8080"): Port for the HTTP/HTTPS server.
- `-tls` (bool, default false): Enable TLS/HTTPS.
- `-cert` (string, default "cert.pem"): Path to TLS certificate (required if -tls is set).
- `-key` (string, default "key.pem"): Path to TLS private key.
- `-storage` (string, default "data/device.json"): Path to device storage file.
- `-install` (bool, default false): Install as Windows service.
- `-uninstall` (bool, default false): Uninstall Windows service.

## Network Configuration

1. **Find Windows IP Address:**
   ```bash
   ipconfig
   ```

2. **Configure Firewall:**
   ```powershell
   # Allow port 8080 through Windows Firewall
   New-NetFirewallRule -DisplayName "Pantoupper API" -Direction Inbound -Protocol TCP -LocalPort 8080 -Action Allow
   ```

3. **Android App Configuration:**
   - Set the Windows IP address in your Android app
   - Ensure both devices are on the same local network
   - Port: 8080 (default)

## Data Collection Details

### Static Data
- **Processor**: Name, manufacturer, cores, architecture, clock speed
- **Memory**: Total physical memory
- **Disk**: Model, interface type, size, serial number, firmware
- **OS**: Name, version, build, architecture, install date, boot time
- **System**: Manufacturer, model, BIOS info, serial number

### Real-time Data
- **CPU**: Total usage percentage, per-core usage
- **Memory**: Available memory, used percentage
- **Disk I/O**: Read/write bytes per second
- **Processes**: Top processes by CPU, memory, disk I/O (filtered)
