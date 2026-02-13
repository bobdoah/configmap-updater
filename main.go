package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

var (
	clientset *kubernetes.Clientset
	htmlTemplate = `
<!DOCTYPE html>
<html>
<head>
    <title>ConfigMap Updater</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            max-width: 800px;
            margin: 50px auto;
            padding: 20px;
        }
        h1 {
            color: #333;
        }
        .form-group {
            margin-bottom: 15px;
        }
        label {
            display: block;
            margin-bottom: 5px;
            font-weight: bold;
        }
        input[type="text"], textarea {
            width: 100%;
            padding: 8px;
            border: 1px solid #ddd;
            border-radius: 4px;
            box-sizing: border-box;
        }
        textarea {
            min-height: 150px;
            font-family: monospace;
        }
        button {
            background-color: #4CAF50;
            color: white;
            padding: 10px 20px;
            border: none;
            border-radius: 4px;
            cursor: pointer;
            font-size: 16px;
        }
        button:hover {
            background-color: #45a049;
        }
        .message {
            padding: 10px;
            margin: 10px 0;
            border-radius: 4px;
        }
        .success {
            background-color: #d4edda;
            color: #155724;
            border: 1px solid #c3e6cb;
        }
        .error {
            background-color: #f8d7da;
            color: #721c24;
            border: 1px solid #f5c6cb;
        }
        .help-text {
            font-size: 12px;
            color: #666;
            margin-top: 5px;
        }
    </style>
</head>
<body>
    <h1>ConfigMap Updater</h1>
    <p>Update environment variables in a Kubernetes ConfigMap</p>

    {{if .Message}}
    <div class="message {{.MessageType}}">{{.Message}}</div>
    {{end}}

    <form method="POST" action="/update">
        <div class="form-group">
            <label for="namespace">Namespace:</label>
            <input type="text" id="namespace" name="namespace" value="{{.Namespace}}" placeholder="default">
            <div class="help-text">The Kubernetes namespace where the ConfigMap exists</div>
        </div>

        <div class="form-group">
            <label for="configmap">ConfigMap Name:</label>
            <input type="text" id="configmap" name="configmap" value="{{.ConfigMap}}" required>
            <div class="help-text">Name of the ConfigMap to update</div>
        </div>

        <div class="form-group">
            <label for="data">Environment Variables (KEY=VALUE format, one per line):</label>
            <textarea id="data" name="data" required>{{.Data}}</textarea>
            <div class="help-text">Example:<br>DATABASE_URL=postgres://localhost:5432/mydb<br>API_KEY=secret123<br>LOG_LEVEL=info</div>
        </div>

        <button type="submit">Update ConfigMap</button>
    </form>

    <h2>API Usage</h2>
    <p>You can also use curl to update ConfigMaps:</p>
    <pre>curl -X POST http://localhost:8080/api/update \
  -H "Content-Type: application/json" \
  -d '{
    "namespace": "default",
    "configmap": "my-config",
    "data": {
      "DATABASE_URL": "postgres://localhost:5432/mydb",
      "API_KEY": "secret123"
    }
  }'</pre>
</body>
</html>
`
)

type UpdateRequest struct {
	Namespace string            `json:"namespace"`
	ConfigMap string            `json:"configmap"`
	Data      map[string]string `json:"data"`
}

type PageData struct {
	Namespace   string
	ConfigMap   string
	Data        string
	Message     string
	MessageType string
}

func init() {
	config, err := rest.InClusterConfig()
	if err != nil {
		log.Printf("Failed to get in-cluster config: %v. Trying out-of-cluster config...", err)
		// For local development, you might want to use kubeconfig
		// config, err = clientcmd.BuildConfigFromFlags("", filepath.Join(os.Getenv("HOME"), ".kube", "config"))
		log.Fatal("Running outside cluster is not supported in this version")
	}

	clientset, err = kubernetes.NewForConfig(config)
	if err != nil {
		log.Fatalf("Failed to create Kubernetes client: %v", err)
	}
}

func main() {
	http.HandleFunc("/", handleHome)
	http.HandleFunc("/update", handleFormUpdate)
	http.HandleFunc("/api/update", handleAPIUpdate)
	http.HandleFunc("/health", handleHealth)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting ConfigMap Updater on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.New("home").Parse(htmlTemplate)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	data := PageData{
		Namespace: "default",
	}
	tmpl.Execute(w, data)
}

func handleFormUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		renderError(w, "Failed to parse form", err)
		return
	}

	namespace := r.FormValue("namespace")
	if namespace == "" {
		namespace = "default"
	}
	configMapName := r.FormValue("configmap")
	dataStr := r.FormValue("data")

	// Parse the data field (KEY=VALUE format)
	data := make(map[string]string)
	lines := strings.Split(dataStr, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			renderError(w, "Invalid data format", fmt.Errorf("line '%s' is not in KEY=VALUE format", line))
			return
		}
		data[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
	}

	if err := updateConfigMap(namespace, configMapName, data); err != nil {
		renderError(w, "Failed to update ConfigMap", err)
		return
	}

	// Success - render page with success message
	tmpl, _ := template.New("home").Parse(htmlTemplate)
	pageData := PageData{
		Namespace:   namespace,
		ConfigMap:   configMapName,
		Data:        dataStr,
		Message:     fmt.Sprintf("Successfully updated ConfigMap '%s' in namespace '%s'", configMapName, namespace),
		MessageType: "success",
	}
	tmpl.Execute(w, pageData)
}

func handleAPIUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON", "details": err.Error()})
		return
	}

	if req.Namespace == "" {
		req.Namespace = "default"
	}

	if req.ConfigMap == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "ConfigMap name is required"})
		return
	}

	if len(req.Data) == 0 {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Data is required"})
		return
	}

	if err := updateConfigMap(req.Namespace, req.ConfigMap, req.Data); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to update ConfigMap", "details": err.Error()})
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"message":   "ConfigMap updated successfully",
		"namespace": req.Namespace,
		"configmap": req.ConfigMap,
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

func updateConfigMap(namespace, name string, data map[string]string) error {
	ctx := context.Background()

	// Get the existing ConfigMap
	configMap, err := clientset.CoreV1().ConfigMaps(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get ConfigMap: %w", err)
	}

	// Update the data field
	if configMap.Data == nil {
		configMap.Data = make(map[string]string)
	}

	for key, value := range data {
		configMap.Data[key] = value
	}

	// Update the ConfigMap
	_, err = clientset.CoreV1().ConfigMaps(namespace).Update(ctx, configMap, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update ConfigMap: %w", err)
	}

	log.Printf("Successfully updated ConfigMap '%s' in namespace '%s' with %d keys", name, namespace, len(data))
	return nil
}

func renderError(w http.ResponseWriter, message string, err error) {
	tmpl, _ := template.New("home").Parse(htmlTemplate)
	pageData := PageData{
		Message:     fmt.Sprintf("%s: %v", message, err),
		MessageType: "error",
	}
	tmpl.Execute(w, pageData)
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
