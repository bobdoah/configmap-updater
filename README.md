# ConfigMap Updater

A Go web application that runs in Kubernetes and provides both a REST API and web interface for updating ConfigMap data fields with environment variables. The application is configured for a single ConfigMap and includes HTTP Basic Authentication.

## Features

- **View Current ConfigMap Data**: Display all current key-value pairs in the ConfigMap
- **REST API**: Update ConfigMaps using curl or any HTTP client with JSON payloads
- **Web Interface**: Simple HTML form for viewing and updating ConfigMap values
- **Basic Authentication**: HTTP Basic Auth protection for all endpoints
- **Single ConfigMap Configuration**: Configured via environment variables for one specific ConfigMap
- **Kubernetes Native**: Uses in-cluster configuration and RBAC
- **Health Checks**: Built-in health endpoint for liveness/readiness probes

## Prerequisites

- Kubernetes cluster (v1.20+)
- kubectl configured to access your cluster
- Docker (for building the image)

## Quick Start

### 1. Configure Authentication

Edit `k8s/secret.yaml` to set your desired username and password:

```yaml
stringData:
  username: admin
  password: your-secure-password-here
```

### 2. Configure Target ConfigMap

Edit `k8s/deployment.yaml` to specify which ConfigMap to manage:

```yaml
env:
  - name: CONFIGMAP_NAME
    value: "my-config"  # Change to your ConfigMap name
  - name: CONFIGMAP_NAMESPACE
    value: "default"    # Change to your namespace
```

### 3. Build the Docker Image

```bash
docker build -t configmap-updater:latest .
```

If using Minikube, use the Minikube Docker daemon:

```bash
eval $(minikube docker-env)
docker build -t configmap-updater:latest .
```

### 4. Deploy to Kubernetes

```bash
kubectl apply -f k8s/
```

This will create:
- ServiceAccount for the application
- ClusterRole with ConfigMap permissions
- ClusterRoleBinding to link the role and service account
- Secret with authentication credentials
- Deployment running the application
- Service to expose the application
- Example ConfigMap for testing

### 5. Access the Application

Port-forward to access the service locally:

```bash
kubectl port-forward svc/configmap-updater 8080:80
```

Then open your browser to: http://localhost:8080

You'll be prompted for username and password (as configured in the Secret).

## Usage

### Web Interface

1. Navigate to http://localhost:8080
2. Enter your username and password when prompted
3. View the current ConfigMap values displayed on the page
4. Enter new key-value pairs in `KEY=VALUE` format (one per line) in the text area
5. Click "Update ConfigMap" to apply changes

The interface shows:
- **Current ConfigMap**: Name and namespace being managed
- **Current Values**: All existing keys and their values
- **Update Form**: Text area to add or modify key-value pairs

Example input:
```
DATABASE_URL=postgres://localhost:5432/mydb
API_KEY=secret123
LOG_LEVEL=info
DEBUG=true
```

### REST API

#### View Current ConfigMap Data

```bash
curl -u admin:password http://localhost:8080/api/data
```

Response:
```json
{
  "namespace": "default",
  "configmap": "my-config",
  "data": {
    "DATABASE_URL": "postgres://localhost:5432/mydb",
    "API_KEY": "secret123",
    "LOG_LEVEL": "info"
  }
}
```

#### Update ConfigMap

```bash
curl -u admin:password -X POST http://localhost:8080/api/update \
  -H "Content-Type: application/json" \
  -d '{
    "data": {
      "DATABASE_URL": "postgres://db:5432/app",
      "REDIS_URL": "redis://redis:6379",
      "APP_ENV": "production"
    }
  }'
```

Response on success:
```json
{
  "message": "ConfigMap updated successfully",
  "namespace": "default",
  "configmap": "my-config"
}
```

### Health Check Endpoint

The health endpoint does not require authentication:

```bash
curl http://localhost:8080/health
```

Response:
```json
{
  "status": "healthy"
}
```

## API Reference

All API endpoints (except `/health`) require HTTP Basic Authentication.

### GET /api/data

Retrieves the current ConfigMap data.

**Authentication:** Required

**Response:**
```json
{
  "namespace": "string",
  "configmap": "string",
  "data": {
    "KEY1": "value1",
    "KEY2": "value2"
  }
}
```

**Response Codes:**
- `200 OK`: Data retrieved successfully
- `401 Unauthorized`: Authentication failed
- `500 Internal Server Error`: Failed to get ConfigMap

### POST /api/update

Updates the ConfigMap with the provided key-value pairs. This merges with existing data (does not replace).

**Authentication:** Required

**Request Body:**
```json
{
  "data": {
    "KEY1": "value1",
    "KEY2": "value2"
  }
}
```

**Response Codes:**
- `200 OK`: ConfigMap updated successfully
- `400 Bad Request`: Invalid request (missing or invalid data)
- `401 Unauthorized`: Authentication failed
- `500 Internal Server Error`: Failed to update ConfigMap

### GET /health

Health check endpoint for Kubernetes probes.

**Authentication:** Not required

**Response:**
```json
{
  "status": "healthy"
}
```

## Configuration

### Environment Variables

The following environment variables must be set in the deployment:

- `CONFIGMAP_NAME` (required): Name of the ConfigMap to manage
- `CONFIGMAP_NAMESPACE` (required): Namespace where the ConfigMap exists (default: "default")
- `AUTH_USERNAME` (required): Username for HTTP Basic Auth (loaded from Secret)
- `AUTH_PASSWORD` (required): Password for HTTP Basic Auth (loaded from Secret)
- `PORT` (optional): Port to run the server on (default: 8080)

### RBAC Permissions

The application requires the following permissions on ConfigMaps:
- `get`: Read ConfigMap data
- `list`: List ConfigMaps
- `update`: Update ConfigMap data
- `patch`: Patch ConfigMap data

By default, the ClusterRole grants these permissions cluster-wide. To restrict to specific namespaces, modify the ClusterRole to a Role and apply it per namespace.

## Security Considerations

1. **Basic Authentication**: The application uses HTTP Basic Authentication. For production:
   - Always use HTTPS/TLS to encrypt credentials in transit
   - Use strong passwords (consider generating them)
   - Rotate credentials regularly
   - Consider implementing rate limiting

2. **Secret Management**:
   - The authentication credentials are stored in a Kubernetes Secret
   - Never commit actual credentials to version control
   - Use external secret management (e.g., Vault, External Secrets Operator) for production

3. **RBAC**:
   - The application uses a ServiceAccount with minimal required permissions
   - For production, use a Role instead of ClusterRole to limit scope to a single namespace

4. **Network Policies**:
   - Implement network policies to restrict which pods can access the service
   - Only allow access from authorized sources

5. **TLS/HTTPS**:
   - For production, configure TLS using:
     - Ingress with TLS termination
     - Service mesh (Istio, Linkerd)
     - cert-manager for automatic certificate management

6. **Single ConfigMap Scope**:
   - The application can only modify one ConfigMap (configured at deployment)
   - This reduces the blast radius of potential security issues

## Development

### Local Testing (Outside Cluster)

The current version requires running inside a Kubernetes cluster. For local development, you can modify the `init()` function in `main.go` to support out-of-cluster configuration using kubeconfig.

### Building and Testing

```bash
# Build the binary
make build

# Build Docker image
make docker-build

# Deploy to Kubernetes
make deploy

# View logs
make logs

# Port forward for local access
make port-forward

# Remove from Kubernetes
make undeploy
```

### Project Structure

```
.
├── main.go                      # Main application code
├── go.mod                       # Go module dependencies
├── Dockerfile                   # Container image definition
├── Makefile                     # Build and deployment commands
├── k8s/                         # Kubernetes manifests
│   ├── serviceaccount.yaml      # Service account
│   ├── clusterrole.yaml         # RBAC role
│   ├── clusterrolebinding.yaml  # RBAC binding
│   ├── secret.yaml              # Authentication credentials
│   ├── deployment.yaml          # Application deployment
│   ├── service.yaml             # Service definition
│   └── example-configmap.yaml   # Example ConfigMap for testing
└── README.md                    # This file
```

## Troubleshooting

### Check Pod Status

```bash
kubectl get pods -l app=configmap-updater
```

### View Logs

```bash
kubectl logs -l app=configmap-updater -f
```

### Common Issues

1. **Authentication Failed (401)**
   - Verify the credentials in the Secret match what you're using
   ```bash
   kubectl get secret configmap-updater-auth -o yaml
   ```

2. **Permission Denied**: Ensure RBAC is properly configured
   ```bash
   kubectl describe clusterrolebinding configmap-updater
   ```

3. **Pod Not Starting**: Check events and logs
   ```bash
   kubectl describe pod -l app=configmap-updater
   kubectl logs -l app=configmap-updater
   ```

   Common startup errors:
   - Missing environment variables (CONFIGMAP_NAME, AUTH_USERNAME, AUTH_PASSWORD)
   - Secret not found
   - ConfigMap doesn't exist

4. **ConfigMap Not Found**: Verify the ConfigMap exists
   ```bash
   kubectl get configmap my-config -n default
   ```

   If it doesn't exist, create it:
   ```bash
   kubectl create configmap my-config --from-literal=INITIAL_KEY=initial_value
   ```

## Examples

### Complete Setup Example

```bash
# 1. Create the ConfigMap to manage
kubectl create configmap my-config --from-literal=APP_ENV=dev

# 2. Update credentials in k8s/secret.yaml, then deploy everything
kubectl apply -f k8s/

# 3. Wait for pod to be ready
kubectl wait --for=condition=ready pod -l app=configmap-updater --timeout=60s

# 4. Port forward
kubectl port-forward svc/configmap-updater 8080:80 &

# 5. View current data
curl -u admin:changeme http://localhost:8080/api/data

# 6. Update the ConfigMap
curl -u admin:changeme -X POST http://localhost:8080/api/update \
  -H "Content-Type: application/json" \
  -d '{
    "data": {
      "DATABASE_URL": "postgres://db:5432/app",
      "REDIS_URL": "redis://redis:6379",
      "APP_ENV": "production"
    }
  }'

# 7. Verify the update
kubectl get configmap my-config -o yaml
```

### Using with Different Namespaces

To manage a ConfigMap in a different namespace:

1. Update `k8s/deployment.yaml`:
   ```yaml
   - name: CONFIGMAP_NAMESPACE
     value: "production"  # Your namespace
   ```

2. Update `k8s/serviceaccount.yaml` to use the same namespace

3. Convert ClusterRole to Role scoped to that namespace:
   ```yaml
   apiVersion: rbac.authorization.k8s.io/v1
   kind: Role
   metadata:
     name: configmap-updater
     namespace: production
   # ... rest of role definition
   ```

4. Update the RoleBinding accordingly

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
