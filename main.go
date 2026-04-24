package main

import (
	"fmt"
	"os"
	"github.com/stripe/utils"
)

func main() {
	secretKey, exists := os.LookupEnv("STRIPE_SECRET_KEY")

	if !exists {
		panic("STRIPE_SECRET_KEY environment variable not set")
	}

	stripeProvider := utils.NewStripeProvider(secretKey, "http://localhost:3000/success", "http://localhost:3000/cancel")

	config := utils.StripePaymentConfig{
		Currency: "usd",
		Method:   []string{"card"},
		Mode:     "payment",
	}

	customerID := "cus_1234567890"

	session, err := stripeProvider.CreateCheckoutSession(
		[]utils.LineItem{
			{
				Name:      "T-shirt",
				UnitPrice: 2000,
				Quantity:  2,
			},
		},
		nil,
		customerID,
		config,
	)

	if err != nil {
		fmt.Printf("Error creating checkout session: %v\n", err)
		return
	}

	fmt.Println(session)
}
