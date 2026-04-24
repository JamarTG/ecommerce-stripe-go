package handler


type PaymentHandler struct {}

func NewPaymentHandler() *PaymentHandler {
	return &PaymentHandler{}
}


func (h *PaymentHandler) CreateCheckoutSession() {
	// TODO: Implement the logic to create a checkout session using the StripeProvider service

	// This will involve:
	// 1. Validating the incoming request data (e.g., line items, customer info)
	// 2. Calling the StripeProvider's CreateCheckoutSession method with the appropriate parameters
	// 3. Handling any errors that may occur during the session creation process
	// 4. Returning a response to the client with the session details or an error message

	
}

func (h *PaymentHandler) CreateCustomer() {}



