package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stripe/internal/model"
	"github.com/stripe/internal/service"
	"github.com/stripe/utils"
)

type PaymentController struct {
	stripeService *service.StripeProvider
}

func NewPaymentController(stripeProvider *service.StripeProvider) *PaymentController {
	return &PaymentController{
		stripeProvider,
	}
}

type CreateSessionCheckoutRequest struct {
	LineItems  []model.LineItem `json:"lineItems"`
	CouponCode *string          `json:"couponCode,omitempty"`
	CustomerID string           `json:"customerID"`
}

// lineItems []model.LineItem, couponCode *string,  customerID string, config StripePaymentConfig) (*stripe.CheckoutSession, error

func (h *PaymentController) CreateCheckoutSession(c *gin.Context){

	var req CreateSessionCheckoutRequest

	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	stripePaymentConfig := service.StripePaymentConfig{
		Currency: "jmd",
		Method: []string{"card"},
		Mode: "payment",

	}

	cs,err := h.stripeService.CreateCheckoutSession(req.LineItems,req.CouponCode,req.CustomerID,stripePaymentConfig)

	if err != nil {
		c.JSON(http.StatusBadGateway, "Failed to create stripe checkout session")
	}

	utils.OK(c,cs,http.StatusCreated)

}

func (h *PaymentController) CreateCustomer(c *gin.Context) {}
