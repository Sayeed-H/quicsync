// cmd/admin-server/main.go
package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var logger = logrus.New()

type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
}

type StatusResponse struct {
	Service     string                 `json:"service"`
	Uptime      string                 `json:"uptime"`
	Regions     []string              `json:"regions"`
	Connections map[string]interface{} `json:"connections"`
}

var startTime = time.Now()

var rootCmd = &cobra.Command{
	Use:   "quicsync-admin",
	Short: "QuicSync Admin Dashboard",
	Run:   runServer,
}

func init() {
	rootCmd.Flags().String("port", "3000", "Server port")
	rootCmd.Flags().String("log-level", "info", "Log level")
}

func runServer(cmd *cobra.Command, args []string) {
	port, _ := cmd.Flags().GetString("port")
	logLevel, _ := cmd.Flags().GetString("log-level")

	level, err := logrus.ParseLevel(logLevel)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/health", healthHandler).Methods("GET")
	api.HandleFunc("/status", statusHandler).Methods("GET")

	// Serve static files (placeholder)
	r.HandleFunc("/", indexHandler).Methods("GET")

	logger.Infof("Starting QuicSync Admin Server on port %s", port)
	logger.Fatal(http.ListenAndServe(":"+port, r))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Version:   "1.0.0",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	uptime := time.Since(startTime).Round(time.Second)

	response := StatusResponse{
		Service: "QuicSync Admin",
		Uptime:  uptime.String(),
		Regions: []string{"us-east-1", "eu-west-1", "ap-south-1"},
		Connections: map[string]interface{}{
			"nats":     "connected",
			"postgres": "3 regions",
			"quic":     "listening",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	html := `
<!DOCTYPE html>
<html>
<head>
    <title>QuicSync Admin</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .status { background: #e8f5e8; padding: 20px; border-radius: 5px; }
        .endpoint { background: #f5f5f5; padding: 10px; margin: 10px 0; border-radius: 3px; }
    </style>
</head>
<body>
    <h1>🚀 QuicSync Admin Dashboard</h1>
    <div class="status">
        <h2>System Status: ✅ Online</h2>
        <p>Admin server is running successfully!</p>
    </div>
    
    <h3>API Endpoints:</h3>
    <div class="endpoint">
        <strong>GET /api/health</strong> - Health check
        <br><a href="/api/health" target="_blank">Test endpoint</a>
    </div>
    <div class="endpoint">
        <strong>GET /api/status</strong> - Detailed status
        <br><a href="/api/status" target="_blank">Test endpoint</a>
    </div>
    
    <h3>Next Steps:</h3>
    <ul>
        <li>Start replication agents</li>
        <li>Monitor replication status</li>
        <li>View performance metrics</li>
    </ul>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		logger.Fatal(err)
	}
}