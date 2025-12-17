package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"go-dodo/internal/core"
	"go-dodo/internal/lib"

	"github.com/dodopayments/dodopayments-go"
)

type CheckoutRequest struct {
	ProductID string           `json:"product_id"`
	Quantity  int64            `json:"quantity"`
	Customer  lib.CustomerData `json:"customer"`
}

type CheckoutResponse struct {
	SessionID   string `json:"session_id"`
	CheckoutURL string `json:"checkout_url"`
}

type CheckoutHandler struct {
	client *dodopayments.Client
	config *core.Config
}

func NewCheckoutHandler(client *dodopayments.Client, config *core.Config) *CheckoutHandler {
	return &CheckoutHandler{
		client: client,
		config: config,
	}
}

func (h *CheckoutHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CheckoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Error decoding request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.ProductID == "" {
		http.Error(w, "product_id is required", http.StatusBadRequest)
		return
	}

	if req.Quantity <= 0 {
		req.Quantity = 1
	}

	params := dodopayments.CheckoutSessionNewParams{
		CheckoutSessionRequest: dodopayments.CheckoutSessionRequestParam{
			ProductCart: dodopayments.F([]dodopayments.CheckoutSessionRequestProductCartParam{{
				ProductID: dodopayments.F(req.ProductID),
				Quantity:  dodopayments.F(req.Quantity),
			}}),
			ReturnURL: dodopayments.F(h.config.DodoPaymentsReturnURL),
		},
	}

	if req.Customer.Email != "" {
		params.CheckoutSessionRequest.Customer = dodopayments.F[dodopayments.CustomerRequestUnionParam](
			lib.CreateCustomerPayload(req.Customer),
		)
	}

	ctx := context.Background()
	session, err := h.client.CheckoutSessions.New(ctx, params)
	if err != nil {
		log.Printf("Error creating checkout session: %v", err)
		http.Error(w, "Failed to create checkout session", http.StatusInternalServerError)
		return
	}

	response := CheckoutResponse{
		SessionID:   session.SessionID,
		CheckoutURL: session.CheckoutURL,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
