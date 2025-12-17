package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"

	"go-dodo/internal/api"
	"go-dodo/internal/core"
	"go-dodo/internal/lib"

	"github.com/dodopayments/dodopayments-go"
	"github.com/dodopayments/dodopayments-go/option"
)

func main() {
	config, err := core.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	var clientOptions []option.RequestOption
	clientOptions = append(clientOptions, option.WithBearerToken(config.DodoPaymentsAPIKey))

	if config.DodoPaymentsEnvironment == "test_mode" {
		clientOptions = append(clientOptions, option.WithEnvironmentTestMode())
	}

	client := dodopayments.NewClient(clientOptions...)

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		serveHomePage(w, r)
	})

	checkoutHandler := api.NewCheckoutHandler(client, config)
	mux.Handle("/api/checkout", checkoutHandler)

	portalHandler := api.NewPortalHandler(client)
	mux.Handle("/api/customer-portal", portalHandler)

	webhookHandler := api.NewWebhookHandler(client, config)
	mux.Handle("/api/webhook", webhookHandler)

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	addr := fmt.Sprintf(":%s", config.Port)
	log.Printf("🚀 Server starting on http://localhost%s", addr)
	log.Printf("📝 Environment: %s", config.DodoPaymentsEnvironment)
	log.Printf("🔗 Webhook endpoint: http://localhost%s/api/webhook", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func serveHomePage(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.New("base.html").Funcs(template.FuncMap{
		"divf": func(a, b int64) float64 {
			return float64(a) / float64(b)
		},
	}).ParseFiles("templates/base.html", "templates/index.html")

	if err != nil {
		log.Printf("Error parsing templates: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	data := struct {
		Title    string
		Products []lib.Product
	}{
		Title:    "Pricing",
		Products: lib.Products,
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Error executing template: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
