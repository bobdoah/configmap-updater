.PHONY: build run docker-build deploy clean

# Build the Go binary
build:
	go build -o configmap-updater .

# Run locally (requires kubeconfig)
run:
	go run main.go

# Build Docker image
docker-build:
	docker build -t configmap-updater:latest .

# Deploy to Kubernetes
deploy:
	kubectl apply -f k8s/

# Remove from Kubernetes
undeploy:
	kubectl delete -f k8s/

# Clean up
clean:
	rm -f configmap-updater

# View logs
logs:
	kubectl logs -l app=configmap-updater -f

# Port forward to access locally
port-forward:
	kubectl port-forward svc/configmap-updater 8080:80
