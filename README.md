# Dodo Payments Go Boilerplate

<a href="https://discord.gg/bYqAp4ayYh">
    <img src="https://img.shields.io/discord/1305511580854779984?label=Join%20Discord&logo=discord" alt="Join Discord" />
</a>

A minimal, production-ready Go boilerplate for integrating [Dodo Payments](https://dodopayments.com/). This project demonstrates how to implement checkout flows, handle webhooks, and manage customer portals using the `dodopayments-go` SDK.

## ✨ Features

- **Quick Setup** - Get started in under 5 minutes
- **Payment Integration** - Pre-configured checkout flow using `dodopayments-go` SDK
- **Modern UI** - Clean, dark-themed pricing page
- **Webhook Handling** - Securely verify and process payment events
- **Customer Portal** - Self-serve subscription management
- **Go Best Practices** - Clean architecture with `cmd`, `internal`, and `templates`
- **Pre-filled Checkout** - Demonstrates passing customer data to improve UX

## Prerequisites

Before you begin, make sure you have:

- **Go 1.24+** (matches `go.mod`)
- **Dodo Payments Account** (to access API and Webhook Keys from dashboard)

## 🚀 Quick Start

### 1. Clone the Repository
```bash
git clone https://github.com/dodopayments/go-boilerplate.git
cd go-boilerplate
```

### 2. Install Dependencies
```bash
make install
```

### 3. Configure Environment Variables
Create a `.env` file:
```bash
cp .env.example .env
```
Update the values with your Dodo Payments credentials:

```env
DODO_PAYMENTS_API_KEY=your_api_key_here
DODO_PAYMENTS_WEBHOOK_KEY=your_webhook_signing_key_here
DODO_PAYMENTS_RETURN_URL=http://localhost:8000
DODO_PAYMENTS_ENVIRONMENT=test_mode
```

### 4. Run the Server
```bash
make run
```
Open [http://localhost:8000](http://localhost:8000) to see your pricing page!

## � Project Structure

```
.
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── api/             # API handlers (Checkout, Portal, Webhook)
│   ├── core/            # Configuration and system core
│   └── lib/             # Shared logic (Products, Customer utils)
├── templates/           # HTML templates
├── Makefile             # Build and run commands
└── README.md
```
*(Note: Templates are located in `templates/` directory)*

## 🛠️ Customization

### Update Product Information
Edit `internal/lib/products.go` to modify:
- Product IDs (from your Dodo dashboard)
- Name
- Descriptions
- Pricing
- Features

```go
var Products = []Product{
    {
        ProductID:   "pdt_001", // Replace with your product ID
        Name:        "Basic Plan",
        // ...
    },
}
```

### Pre-fill Customer Data
In `templates/index.html`, you can update the default customer data passed to the checkout and portal:

```javascript
const customerData = {
    name: "John Doe",  // Replace with actual logged-in user's name
    email: "john@example.com"  // Replace with actual logged-in user's email
};
```
In a production app, you would dynamically inject these values from your authentication system.

## 💳 Webhook Events

The boilerplate demonstrates handling webhook events in `internal/api/webhook.go`. Supported events include:

- `subscription.active` - Triggered when a subscription becomes active
- `payment.succeeded` - Triggered when a payment is successful

## 🚀 Deployment

### Deploy to Vercel

Click the button below to deploy your own instance to Vercel:

[![Deploy with Vercel](https://vercel.com/button)](https://vercel.com/new/clone?repository-url=https%3A%2F%2Fgithub.com%2Fdodopayments%2Fgo-boilerplate.git)

### Update Webhook URL
After deploying, update your webhook URL in the [Dodo Payments Dashboard](https://app.dodopayments.com/developer/webhooks):

```
https://yourdomain.com/api/webhook
```

## Learn More & Support
- [Dodo Payments Documentation](https://docs.dodopayments.com/)
- [Go SDK Documentation](https://github.com/dodopayments/dodopayments-go)
- [Join our Discord](https://discord.gg/bYqAp4ayYh)
