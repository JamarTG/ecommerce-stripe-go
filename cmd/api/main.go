package main

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	routing "github.com/stripe/internal"
	"github.com/stripe/internal/controller"
	"github.com/stripe/internal/service"
)

func testEnvFile() {
	err := godotenv.Load()

	if err != nil {
		panic("Error loading .env file")
	}
}


func main() {

	testEnvFile()

	stripeSecretKey :=  os.Getenv("STRIPE_SECRET_KEY")
	successURL :=  os.Getenv("SUCCESS_URL")
	cancelURL :=  os.Getenv("CANCEL_URL")

	stripeService := service.NewStripeProvider(
		stripeSecretKey,
		successURL,
		cancelURL,
	)


	router := gin.Default()

	paymentController := controller.NewPaymentController(stripeService)

	routing.SetupRouter(router, paymentController)

	router.GET("/ping", func(c *gin.Context){
		c.JSON(http.StatusOK, gin.H{
			"message" : "pong",
		})
	})

	router.Run()
}


// secretKey, exists := os.LookupEnv("STRIPE_SECRET_KEY")
	// customerID, exists := os.LookupEnv("STRIPE_CUSTOMER_ID")

	// if !exists {
	// 	panic("STRIPE_SECRET_KEY environment variable not set")
	// }

	// stripeProvider := utils.NewStripeProvider(secretKey, "http://localhost:3000/success", "http://localhost:3000/cancel")

	// config := utils.StripePaymentConfig{
	// 	Currency: "usd",
	// 	Method:   []string{"card"},
	// 	Mode:     "payment",
	// }
	
	// customerID, err := stripeProvider.CreateStripeCustomer("jamarimcfarlane12@gmail.com","JamariTheGreat", []string{"en"})

	// if err != nil {
	// 	fmt.Printf("Error creating Stripe customer: %v\n", err)
	// 	return
	// }

	// session, err := stripeProvider.CreateCheckoutSession(
	// 	[]utils.LineItem{
	// 		{
	// 			Name:      "T-shirt",
	// 			UnitPrice: 250,
	// 			Quantity:  2,
	// 		},
	// 	},
	// 	nil,
	// 	customerID,
	// 	config,
	// )

	// if err != nil {
	// 	fmt.Printf("Error creating checkout session: %v\n", err)
	// 	return
	// }

	// fmt.Printf("Checkout link: %v",session.URL)