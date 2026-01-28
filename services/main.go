// Copyright (c) 2024 Nutanix Inc. All rights reserved.
// Access Pulse - IAM Analysis Dashboard
// Separate entry point for the web dashboard

package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"

	log "github.com/sirupsen/logrus"

	"github.com/nutanix-core/iam-analytics-sensor/services/config"
	"github.com/nutanix-core/iam-analytics-sensor/services/server/postgres"
	"github.com/saransh-pandey98/iam-access-pulse/services/server/analyzer"
	"github.com/saransh-pandey98/iam-access-pulse/services/server/api"
)

const DefaultHTTPPort = 6767

var (
	configPath = flag.String("configPath", "services/config/config.yaml", "config path")
	mode       = flag.String("mode", "demo", "Run mode: 'server' (real DB) or 'demo' (mock data)")
	httpPort   = flag.Int("port", DefaultHTTPPort, "HTTP server port")
)

func main() {
	flag.Parse()

	log.SetFormatter(&log.JSONFormatter{})
	log.SetLevel(log.InfoLevel)

	switch *mode {
	case "demo":
		runDemoServer()
	case "server":
		runHTTPServer()
	default:
		log.Fatalf("Unknown mode: %s. Use 'server' or 'demo'", *mode)
	}
}

// runDemoServer starts the HTTP server with mock data (no DB required)
func runDemoServer() {
	log.Info("============================================")
	log.Info("  Access Pulse - IAM Analysis Dashboard")
	log.Info("  Starting in DEMO mode (mock data)")
	log.Info("============================================")
	log.Infof("Dashboard: http://localhost:%d", *httpPort)
	log.Infof("API:       http://localhost:%d/api/v1/", *httpPort)

	mux := http.NewServeMux()
	mockServer := api.NewMockServer()
	mockServer.RegisterRoutes(mux)

	addr := fmt.Sprintf(":%d", *httpPort)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// runHTTPServer starts the HTTP server with real database connection
func runHTTPServer() {
	log.Info("============================================")
	log.Info("  Access Pulse - IAM Analysis Dashboard")
	log.Info("  Starting in SERVER mode (real database)")
	log.Info("============================================")

	c := config.Conf{}
	conf := c.GetConf(configPath)

	if domain, ok := os.LookupEnv("DOMAIN"); ok {
		conf.Zeus.Domain = domain
	}

	psqlThemis, psqlAuthn := postgres.InitDb(conf)
	log.Info("Connected to Postgres databases")

	engine := analyzer.NewEngine(psqlThemis, psqlAuthn)

	mux := http.NewServeMux()
	apiServer := api.NewServer(engine)
	apiServer.RegisterRoutes(mux)

	log.Infof("Dashboard: http://localhost:%d", *httpPort)
	log.Infof("API:       http://localhost:%d/api/v1/", *httpPort)

	addr := fmt.Sprintf(":%d", *httpPort)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
