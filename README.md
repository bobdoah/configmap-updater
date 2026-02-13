# ConfigMap Updater

A Go web application that runs in Kubernetes and provides both a REST API and web interface for updating ConfigMap data fields with environment variables.

## Features

- **REST API**: Update ConfigMaps using curl or any HTTP client
- **Web Interface**: Simple HTML form for updating ConfigMaps
- **Kubernetes Native**: Uses in-cluster configuration and RBAC
- **Health Checks**: Built-in health endpoint for liveness/readiness probes
- **Multi-namespace Support**: Can update ConfigMaps in any namespace (with proper permissions)

## Prerequisites

- Kubernetes cluster (v1.20+)
- kubectl configured to access your cluster
- Docker (for building the image)

## Quick Start

### 1. Build the Docker Image

```bash
docker build -t configmap-updater:latest .
```

If using Minikube, use the Minikube Docker daemon:

```bash
eval $(minikube docker-env)
docker build -t configmap-updater:latest .
```

### 2. Deploy to Kubernetes

```bash
kubectl apply -f k8s/
```

This will create:
- ServiceAccount for the application
- ClusterRole with ConfigMap permissions
- ClusterRoleBinding to link the role and service account
- Deployment running the application
- Service to expose the application
- Example ConfigMap for testing

### 3. Access the Application

Port-forward to access the service locally:

```bash
kubectl port-forward svc/configmap-updater 8080:80
```

Then open your browser to: http://localhost:8080

## Usage

### Web Interface

1. Navigate to http://localhost:8080
2. Fill in the form:
   - **Namespace**: The Kubernetes namespace (default: "default")
   - **ConfigMap Name**: Name of the ConfigMap to update
   - **Environment Variables**: Key-value pairs in `KEY=VALUE` format (one per line)
3. Click "Update ConfigMap"

Example input:
```
DATABASE_URL=postgres://localhost:5432/mydb
API_KEY=secret123
LOG_LEVEL=info
DEBUG=true
```

### REST API

Update a ConfigMap using curl:

```bash
curl -X POST http://localhost:8080/api/update \
  -H "Content-Type: application/json" \
  -d '{
    "namespace": "default",
    "configmap": "my-config",
    "data": {
      "DATABASE_URL": "postgres://localhost:5432/mydb",
      "API_KEY": "secret123",
      "LOG_LEVEL": "info"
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

### POST /api/update

Updates a ConfigMap with the provided key-value pairs.

**Request Body:**
```json
{
  "namespace": "string (optional, default: 'default')",
  "configmap": "string (required)",
  "data": {
    "KEY1": "value1",
    "KEY2": "value2"
  }
}
```

**Response Codes:**
- `200 OK`: ConfigMap updated successfully
- `400 Bad Request`: Invalid request (missing required fields)
- `500 Internal Server Error`: Failed to update ConfigMap

## Configuration

### Environment Variables

- `PORT`: Port to run the server on (default: 8080)

### RBAC Permissions

The application requires the following permissions:
- `get`, `list`, `update`, `patch` on ConfigMaps

By default, the ClusterRole grants these permissions cluster-wide. To restrict to specific namespaces, modify the ClusterRole to a Role and apply it per namespace.

## Security Considerations

1. **RBAC**: The application uses a ServiceAccount with minimal required permissions
2. **Namespace Isolation**: Consider using Role/RoleBinding instead of ClusterRole for namespace-specific deployments
3. **Network Policies**: Implement network policies to restrict access to the service
4. **Authentication**: This application doesn't include authentication. Consider adding:
   - Kubernetes API authentication proxy
   - OAuth2 proxy
   - Custom authentication middleware
5. **TLS**: For production, configure TLS/HTTPS using:
   - Ingress with TLS termination
   - Service mesh (Istio, Linkerd)

## Development

### Local Testing (Outside Cluster)

The current version requires running inside a Kubernetes cluster. For local development, you can modify the `init()` function in `main.go` to support out-of-cluster configuration using kubeconfig.

### Project Structure

```
.
├── main.go                      # Main application code
├── go.mod                       # Go module dependencies
├── Dockerfile                   # Container image definition
├── k8s/                         # Kubernetes manifests
│   ├── serviceaccount.yaml      # Service account
│   ├── clusterrole.yaml         # RBAC role
│   ├── clusterrolebinding.yaml  # RBAC binding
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

1. **Permission Denied**: Ensure RBAC is properly configured
   ```bash
   kubectl describe clusterrolebinding configmap-updater
   ```

2. **Pod Not Starting**: Check events
   ```bash
   kubectl describe pod -l app=configmap-updater
   ```

3. **ConfigMap Not Found**: Verify the ConfigMap exists
   ```bash
   kubectl get configmap -n <namespace>
   ```

## Examples

### Create and Update a Test ConfigMap

```bash
# Create a test ConfigMap
kubectl create configmap my-config --from-literal=INITIAL_KEY=initial_value

# Update it via API
curl -X POST http://localhost:8080/api/update \
  -H "Content-Type: application/json" \
  -d '{
    "namespace": "default",
    "configmap": "my-config",
    "data": {
      "DATABASE_URL": "postgres://db:5432/app",
      "REDIS_URL": "redis://redis:6379",
      "APP_ENV": "production"
    }
  }'

# Verify the update
kubectl get configmap my-config -o yaml
```

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
