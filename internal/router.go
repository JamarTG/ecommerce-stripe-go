package routing

import (
	"github.com/gin-gonic/gin"
	"github.com/stripe/internal/controller"
)


func SetupRouter(r *gin.Engine, paymentController *controller.PaymentController) {
	paymentGroup := r.Group("/payments")
	paymentGroup.POST("/checkout-session", paymentController.CreateCheckoutSession)
	paymentGroup.POST("/customer", paymentController.CreateCustomer)
}

