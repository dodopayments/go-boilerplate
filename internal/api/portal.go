package api

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"go-dodo/internal/lib"

	"github.com/dodopayments/dodopayments-go"
)

type PortalRequest struct {
	CustomerID string `json:"customer_id"`
	Email      string `json:"email"`
	Name       string `json:"name"`
}

type PortalResponse struct {
	PortalURL string `json:"portal_url"`
}

type PortalHandler struct {
	client *dodopayments.Client
}

func NewPortalHandler(client *dodopayments.Client) *PortalHandler {
	return &PortalHandler{
		client: client,
	}
}

func (h *PortalHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req PortalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		log.Printf("Error decoding request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.CustomerID == "" && req.Email == "" {
		http.Error(w, "email or customer_id is required", http.StatusBadRequest)
		return
	}

	ctx := context.Background()
	customerID := req.CustomerID

	if customerID == "" && req.Email != "" {
		email := lib.NormalizeEmail(req.Email)

		list, err := h.client.Customers.List(ctx, dodopayments.CustomerListParams{
			Email: dodopayments.F(email),
		})
		if err != nil {
			log.Printf("Error listing customers by email: %v", err)
			http.Error(w, "Failed to lookup customer", http.StatusInternalServerError)
			return
		}

		if len(list.Items) > 0 && list.Items[0].CustomerID != "" {
			customerID = list.Items[0].CustomerID
		} else {
			params := dodopayments.CustomerNewParams{
				Email: dodopayments.F(email),
			}
			if req.Name != "" {
				params.Name = dodopayments.F(req.Name)
			}
			created, err := h.client.Customers.New(ctx, params)
			if err != nil {
				log.Printf("Error creating customer: %v", err)
				http.Error(w, "Failed to create customer", http.StatusInternalServerError)
				return
			}
			customerID = created.CustomerID
		}
	}

	session, err := h.client.Customers.CustomerPortal.New(ctx, customerID, dodopayments.CustomerCustomerPortalNewParams{})
	if err != nil {
		log.Printf("Error creating customer portal session: %v", err)
		http.Error(w, "Failed to create customer portal session", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(PortalResponse{PortalURL: session.Link})
}
