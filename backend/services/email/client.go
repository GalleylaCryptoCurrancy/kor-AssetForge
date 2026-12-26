package email

import (
	"fmt"
)

type EmailClient struct {
	apiKey string
	sender string
}

type EmailMessage struct {
	To       string
	Subject  string
	Template string
	Data     map[string]interface{}
}

func NewEmailClient(apiKey, sender string) *EmailClient {
	return &EmailClient{
		apiKey: apiKey,
		sender: sender,
	}
}

func (c *EmailClient) SendAssetCreatedEmail(to, assetName string) error {
	msg := EmailMessage{
		To:       to,
		Subject:  fmt.Sprintf("Asset Created: %s", assetName),
		Template: "asset_created",
		Data: map[string]interface{}{
			"asset_name": assetName,
		},
	}
	return c.Send(msg)
}

func (c *EmailClient) SendTransferReceivedEmail(to, assetName, fromUser string) error {
	msg := EmailMessage{
		To:       to,
		Subject:  fmt.Sprintf("Transfer Received: %s from %s", assetName, fromUser),
		Template: "transfer_received",
		Data: map[string]interface{}{
			"asset_name": assetName,
			"from_user":  fromUser,
		},
	}
	return c.Send(msg)
}

func (c *EmailClient) SendMarketplaceListingSoldEmail(to, assetName string, price float64) error {
	msg := EmailMessage{
		To:       to,
		Subject:  fmt.Sprintf("Your Listing Sold: %s for $%.2f", assetName, price),
		Template: "listing_sold",
		Data: map[string]interface{}{
			"asset_name": assetName,
			"price":      price,
		},
	}
	return c.Send(msg)
}

func (c *EmailClient) Send(msg EmailMessage) error {
	// Placeholder: integrate SendGrid/AWS SES/Mailgun
	return nil
}
