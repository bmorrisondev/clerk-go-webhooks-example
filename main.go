package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	svix "github.com/svix/svix-webhooks/go"
)

// Set the events as constants to avoid typos
const UserCreatedEvent string = "user.created"
const OrganizationCreatedEvent string = "organization.created"

func main() {
	// Get the secret from the environment variables
	secret := os.Getenv("CLERK_WEBHOOK_SECRET")

	// Setup Svix
	wh, err := svix.NewWebhook(secret)
	if err != nil {
		log.Fatal(err)
	}

	r := gin.Default()
	r.POST("/webhook", func(c *gin.Context) {
		payload, err := io.ReadAll(c.Request.Body)
		defer c.Request.Body.Close()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Verify the webhook with Svix
		// (will throw an error if the secret is incorrect or missing)
		headers := c.Request.Header
		err = wh.Verify(payload, headers)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Parse the payload and handle the event
		var event Event
		err = json.Unmarshal(payload, &event)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}

		// Ex: how to parse the user.created event
		if event.Type == UserCreatedEvent {
			var userData User
			if err := json.Unmarshal(event.Data, &userData); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			}

			// This is where you'd do something with it
			// (Save to database, send an email, notify via Slack, etc.)
			fmt.Printf("Creating record for user %v", userData.ID)
		}

		// Ex: how to paser an organization.created event
		if event.Type == OrganizationCreatedEvent {
			var orgData Organization
			if err := json.Unmarshal(event.Data, &orgData); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			fmt.Printf("Creating record for organization %v\n", orgData.ID)
		}

		c.JSON(200, gin.H{})
	})
	r.Run()
}
