package service

import (
	"github.com/stripe/internal/model"
	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/checkout/session"
	"github.com/stripe/stripe-go/v82/customer"
)

type PaymentService interface {
	CreateStripeCustomer(email string, description string, preferredLocales []string) (string, error)
	CreateCheckoutSession(lineItems []model.LineItem, couponCode *string, customerID string, config StripePaymentConfig) (*stripe.CheckoutSession, error)
}

type StripePaymentConfig struct {
	Currency string
	Method   []string
	Mode     stripe.CheckoutSessionMode
}

type StripeProvider struct {
	SecretKey  string
	SuccessUrl string
	CancelUrl  string
}

func NewStripeProvider(secretKey string, successfulUrl string, cancelUrl string) *StripeProvider {
	stripe.Key = secretKey
	return &StripeProvider{
		SecretKey:  secretKey,
		SuccessUrl: successfulUrl,
		CancelUrl:  cancelUrl,
	}
}

func (s *StripeProvider) CreateStripeCustomer(email string, description string, preferredLocales []string) (string, error) {

	params := &stripe.CustomerParams{
		Description:      stripe.String(description),
		Email:            stripe.String(email),
		PreferredLocales: stripe.StringSlice(preferredLocales),
	}

	c, err := customer.New(params)

	if err != nil {
		return "", err
	}

	return c.ID, nil
}

func (s *StripeProvider) CreateCheckoutSession(lineItems []model.LineItem, couponCode *string, customerID string, config StripePaymentConfig) (*stripe.CheckoutSession, error) {

	stripe.Key = s.SecretKey

	var discounts []*stripe.CheckoutSessionDiscountParams = s.getDiscounts(couponCode)

	params := &stripe.CheckoutSessionParams{
		Customer:           stripe.String(customerID),
		PaymentMethodTypes: stripe.StringSlice(config.Method),
		LineItems:          buildStripeLineItems(lineItems, config.Currency),
		Discounts:          discounts,
		Mode:               stripe.String(string(config.Mode)),
	}

	if s.SuccessUrl != "" {
		params.SuccessURL = stripe.String(s.SuccessUrl)
	}
	if s.CancelUrl != "" {
		params.CancelURL = stripe.String(s.CancelUrl)
	}

	return session.New(params)
}

func (s *StripeProvider) getDiscounts(couponCode *string) []*stripe.CheckoutSessionDiscountParams {

	var discounts []*stripe.CheckoutSessionDiscountParams

	if couponCode != nil {
		discounts = append(discounts, &stripe.CheckoutSessionDiscountParams{
			Coupon: stripe.String(*couponCode),
		})
	}

	return discounts
}

func buildStripeLineItems(items []model.LineItem, currency string) []*stripe.CheckoutSessionLineItemParams {
	var stripeItems []*stripe.CheckoutSessionLineItemParams

	for _, item := range items {
		stripeItem := &stripe.CheckoutSessionLineItemParams{
			PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
				Currency: stripe.String(currency),
				ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
					Name: stripe.String(item.Name),
				},
				UnitAmount: stripe.Int64(item.UnitPrice),
			},
			Quantity: stripe.Int64(item.Quantity),
		}
		stripeItems = append(stripeItems, stripeItem)
	}

	return stripeItems
}
