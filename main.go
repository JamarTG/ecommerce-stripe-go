package main

import (
	"fmt"
	"os"
	"github.com/stripe/utils"
)


func main() {

	secretKey, exists := os.LookupEnv("STRIPE_SECRET_KEY")
	customerID, exists := os.LookupEnv("STRIPE_CUSTOMER_ID")

	if !exists {
		panic("STRIPE_SECRET_KEY environment variable not set")
	}

	stripeProvider := utils.NewStripeProvider(secretKey, "http://localhost:3000/success", "http://localhost:3000/cancel")

	config := utils.StripePaymentConfig{
		Currency: "usd",
		Method:   []string{"card"},
		Mode:     "payment",
	}
	
	// customerID, err := stripeProvider.CreateStripeCustomer("jamarimcfarlane12@gmail.com","JamariTheGreat", []string{"en"})

	// if err != nil {
	// 	fmt.Printf("Error creating Stripe customer: %v\n", err)
	// 	return
	// }

	session, err := stripeProvider.CreateCheckoutSession(
		[]utils.LineItem{
			{
				Name:      "T-shirt",
				UnitPrice: 250,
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

	fmt.Printf("Checkout link: %v",session.URL)
}
