package controller

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stripe/internal/constants"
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
		utils.Fail(c,http.StatusBadRequest,"Bad Request")
		return
	}

	stripePaymentConfig := service.StripePaymentConfig{
		Currency: constants.DefaultCurrency,
		Method: constants.DefaultMethod,
		Mode: constants.DefaultMode,
	}

	cs,err := h.stripeService.CreateCheckoutSession(req.LineItems,req.CouponCode,req.CustomerID,stripePaymentConfig)

	if err != nil {
		fmt.Println(err)
		utils.Fail(c,http.StatusBadGateway,"Failed to create stripe checkout session")
		return
	}

	utils.OK(c,cs,http.StatusCreated)

}

func (h *PaymentController) CreateCustomer(c *gin.Context) {}
