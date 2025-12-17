package lib

import (
	"strings"

	"github.com/dodopayments/dodopayments-go"
)

type CustomerData struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func NormalizeName(name string) string {
	return strings.TrimSpace(name)
}

func CreateCustomerPayload(data CustomerData) dodopayments.NewCustomerParam {
	customer := dodopayments.NewCustomerParam{
		Email: dodopayments.F(NormalizeEmail(data.Email)),
	}

	if data.Name != "" {
		customer.Name = dodopayments.F(NormalizeName(data.Name))
	}

	if data.Phone != "" {
		customer.PhoneNumber = dodopayments.F(data.Phone)
	}

	return customer
}
