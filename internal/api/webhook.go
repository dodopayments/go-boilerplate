package api

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"go-dodo/internal/core"

	"github.com/dodopayments/dodopayments-go"
	"github.com/dodopayments/dodopayments-go/option"
)

type WebhookEvent struct {
	Type      string                 `json:"type"`
	Data      map[string]interface{} `json:"data"`
	CreatedAt string                 `json:"created_at"`
}

type WebhookHandler struct {
	client *dodopayments.Client
	config *core.Config
}

func NewWebhookHandler(client *dodopayments.Client, config *core.Config) *WebhookHandler {
	return &WebhookHandler{client: client, config: config}
}

func (h *WebhookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("error reading webhook body: %v", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if _, err := h.client.Webhooks.Unwrap(body, r.Header, option.WithWebhookKey(h.config.DodoPaymentsWebhookKey)); err != nil {
		log.Printf("webhook verification failed: %v", err)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var event WebhookEvent
	if err := json.Unmarshal(body, &event); err != nil {
		log.Printf("invalid webhook payload: %v", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	h.handleEvent(event)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (h *WebhookHandler) handleEvent(event WebhookEvent) {
	switch event.Type {
	case "payment.succeeded":
		h.handlePaymentSucceeded(event.Data)
	case "payment.failed":
		h.handlePaymentFailed(event.Data)
	case "subscription.active":
		h.handleSubscriptionActive(event.Data)
	case "subscription.renewed":
		h.handleSubscriptionRenewed(event.Data)
	case "subscription.cancelled":
		h.handleSubscriptionCancelled(event.Data)
	case "subscription.updated":
		h.handleSubscriptionUpdated(event.Data)
	case "subscription.on_hold":
	case "subscription.failed":
	case "subscription.expired":
	case "subscription.plan_changed":
	default:
		log.Printf("unhandled event: %s", event.Type)
	}
}

func (h *WebhookHandler) handlePaymentSucceeded(data map[string]interface{}) {
	log.Printf("payment.succeeded: %+v", data)
}

func (h *WebhookHandler) handlePaymentFailed(data map[string]interface{}) {
	log.Printf("payment.failed: %+v", data)
}

func (h *WebhookHandler) handleSubscriptionActive(data map[string]interface{}) {
	log.Printf("subscription.active: %+v", data)
}

func (h *WebhookHandler) handleSubscriptionUpdated(data map[string]interface{}) {
	log.Printf("subscription.updated: %+v", data)
}

func (h *WebhookHandler) handleSubscriptionCancelled(data map[string]interface{}) {
	log.Printf("subscription.cancelled: %+v", data)
}

func (h *WebhookHandler) handleSubscriptionRenewed(data map[string]interface{}) {
	log.Printf("subscription.renewed: %+v", data)
}
