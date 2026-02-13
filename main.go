package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

var (
	clientset       *kubernetes.Clientset
	configMapName   string
	configMapNS     string
	authUsername    string
	authPassword    string
	htmlTemplate = `
<!DOCTYPE html>
<html>
<head>
    <title>ConfigMap Updater</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            max-width: 900px;
            margin: 50px auto;
            padding: 20px;
        }
        h1 {
            color: #333;
        }
        h2 {
            color: #555;
            margin-top: 30px;
        }
        .config-info {
            background-color: #f0f0f0;
            padding: 15px;
            border-radius: 4px;
            margin-bottom: 20px;
        }
        .config-info p {
            margin: 5px 0;
        }
        .form-group {
            margin-bottom: 15px;
        }
        label {
            display: block;
            margin-bottom: 5px;
            font-weight: bold;
        }
        textarea {
            width: 100%;
            padding: 8px;
            border: 1px solid #ddd;
            border-radius: 4px;
            box-sizing: border-box;
            min-height: 200px;
            font-family: monospace;
            font-size: 13px;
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
        .current-values {
            background-color: #f9f9f9;
            padding: 15px;
            border-radius: 4px;
            border: 1px solid #ddd;
        }
        .key-value {
            font-family: monospace;
            padding: 5px;
            margin: 5px 0;
            background-color: #fff;
            border-left: 3px solid #4CAF50;
            padding-left: 10px;
        }
        .key {
            font-weight: bold;
            color: #0066cc;
        }
        .api-example {
            background-color: #f5f5f5;
            padding: 15px;
            border-radius: 4px;
            border-left: 4px solid #4CAF50;
            overflow-x: auto;
        }
        pre {
            margin: 0;
            font-size: 13px;
        }
    </style>
</head>
<body>
    <h1>ConfigMap Updater</h1>

    <div class="config-info">
        <p><strong>ConfigMap:</strong> {{.ConfigMap}}</p>
        <p><strong>Namespace:</strong> {{.Namespace}}</p>
    </div>

    {{if .Message}}
    <div class="message {{.MessageType}}">{{.Message}}</div>
    {{end}}

    {{if .CurrentData}}
    <h2>Current Values</h2>
    <div class="current-values">
        {{if .CurrentData}}
            {{range .CurrentData}}
            <div class="key-value">
                <span class="key">{{.Key}}</span> = {{.Value}}
            </div>
            {{end}}
        {{else}}
            <p>No data in ConfigMap</p>
        {{end}}
    </div>
    {{end}}

    <h2>Update Values</h2>
    <form method="POST" action="/update">
        <div class="form-group">
            <label for="data">Environment Variables (KEY=VALUE format, one per line):</label>
            <textarea id="data" name="data" required>{{.Data}}</textarea>
            <div class="help-text">Enter key-value pairs to add or update. Example:<br>DATABASE_URL=postgres://localhost:5432/mydb<br>API_KEY=secret123<br>LOG_LEVEL=info</div>
        </div>

        <button type="submit">Update ConfigMap</button>
    </form>

    <h2>API Usage</h2>
    <p>View current ConfigMap data:</p>
    <div class="api-example">
        <pre>curl -u username:password http://localhost:8080/api/data</pre>
    </div>

    <p>Update ConfigMap via API:</p>
    <div class="api-example">
        <pre>curl -u username:password -X POST http://localhost:8080/api/update \
  -H "Content-Type: application/json" \
  -d '{
    "data": {
      "DATABASE_URL": "postgres://localhost:5432/mydb",
      "API_KEY": "secret123"
    }
  }'</pre>
    </div>
</body>
</html>
`
)

type UpdateRequest struct {
	Data map[string]string `json:"data"`
}

type KeyValue struct {
	Key   string
	Value string
}

type PageData struct {
	Namespace   string
	ConfigMap   string
	Data        string
	CurrentData []KeyValue
	Message     string
	MessageType string
}

func init() {
	// Read configuration from environment
	configMapName = os.Getenv("CONFIGMAP_NAME")
	if configMapName == "" {
		log.Fatal("CONFIGMAP_NAME environment variable is required")
	}

	configMapNS = os.Getenv("CONFIGMAP_NAMESPACE")
	if configMapNS == "" {
		configMapNS = "default"
	}

	authUsername = os.Getenv("AUTH_USERNAME")
	if authUsername == "" {
		log.Fatal("AUTH_USERNAME environment variable is required")
	}

	authPassword = os.Getenv("AUTH_PASSWORD")
	if authPassword == "" {
		log.Fatal("AUTH_PASSWORD environment variable is required")
	}

	// Initialize Kubernetes client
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

	log.Printf("ConfigMap Updater initialized for '%s' in namespace '%s'", configMapName, configMapNS)
}

func main() {
	http.HandleFunc("/", basicAuth(handleHome))
	http.HandleFunc("/update", basicAuth(handleFormUpdate))
	http.HandleFunc("/api/data", basicAuth(handleAPIData))
	http.HandleFunc("/api/update", basicAuth(handleAPIUpdate))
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

// basicAuth middleware for HTTP Basic Authentication
func basicAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username, password, ok := r.BasicAuth()
		if !ok {
			w.Header().Set("WWW-Authenticate", `Basic realm="ConfigMap Updater"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Use constant time comparison to prevent timing attacks
		usernameMatch := subtle.ConstantTimeCompare([]byte(username), []byte(authUsername)) == 1
		passwordMatch := subtle.ConstantTimeCompare([]byte(password), []byte(authPassword)) == 1

		if !usernameMatch || !passwordMatch {
			w.Header().Set("WWW-Authenticate", `Basic realm="ConfigMap Updater"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next(w, r)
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

	// Get current ConfigMap data
	currentData, err := getConfigMapData()
	if err != nil {
		log.Printf("Error getting ConfigMap data: %v", err)
	}

	data := PageData{
		Namespace:   configMapNS,
		ConfigMap:   configMapName,
		CurrentData: currentData,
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

	if err := updateConfigMap(data); err != nil {
		renderError(w, "Failed to update ConfigMap", err)
		return
	}

	// Get updated ConfigMap data
	currentData, _ := getConfigMapData()

	// Success - render page with success message
	tmpl, _ := template.New("home").Parse(htmlTemplate)
	pageData := PageData{
		Namespace:   configMapNS,
		ConfigMap:   configMapName,
		CurrentData: currentData,
		Message:     fmt.Sprintf("Successfully updated ConfigMap '%s' in namespace '%s'", configMapName, configMapNS),
		MessageType: "success",
	}
	tmpl.Execute(w, pageData)
}

func handleAPIData(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	configMap, err := clientset.CoreV1().ConfigMaps(configMapNS).Get(ctx, configMapName, metav1.GetOptions{})
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{
			"error":   "Failed to get ConfigMap",
			"details": err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"namespace": configMapNS,
		"configmap": configMapName,
		"data":      configMap.Data,
	})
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

	if len(req.Data) == 0 {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Data is required"})
		return
	}

	if err := updateConfigMap(req.Data); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to update ConfigMap", "details": err.Error()})
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"message":   "ConfigMap updated successfully",
		"namespace": configMapNS,
		"configmap": configMapName,
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

func getConfigMapData() ([]KeyValue, error) {
	ctx := context.Background()
	configMap, err := clientset.CoreV1().ConfigMaps(configMapNS).Get(ctx, configMapName, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get ConfigMap: %w", err)
	}

	var result []KeyValue
	for key, value := range configMap.Data {
		result = append(result, KeyValue{Key: key, Value: value})
	}

	// Sort by key for consistent display
	sort.Slice(result, func(i, j int) bool {
		return result[i].Key < result[j].Key
	})

	return result, nil
}

func updateConfigMap(data map[string]string) error {
	ctx := context.Background()

	// Get the existing ConfigMap
	configMap, err := clientset.CoreV1().ConfigMaps(configMapNS).Get(ctx, configMapName, metav1.GetOptions{})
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
	_, err = clientset.CoreV1().ConfigMaps(configMapNS).Update(ctx, configMap, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update ConfigMap: %w", err)
	}

	log.Printf("Successfully updated ConfigMap '%s' in namespace '%s' with %d keys", configMapName, configMapNS, len(data))
	return nil
}

func renderError(w http.ResponseWriter, message string, err error) {
	tmpl, _ := template.New("home").Parse(htmlTemplate)
	currentData, _ := getConfigMapData()
	pageData := PageData{
		Namespace:   configMapNS,
		ConfigMap:   configMapName,
		CurrentData: currentData,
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
