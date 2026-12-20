package postilon_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/postilon/postilon-go"
)

func Example() {
	client := postilon.NewClient(os.Getenv("POSTILON_API_KEY"))

	email, err := client.Emails.Send(context.Background(), &postilon.SendEmailParams{
		From:    "Acme <hello@acme.com>",
		To:      []string{"jane@example.com"},
		Subject: "Your sign-in code",
		HTML:    "<p>Your code is <strong>482913</strong>.</p>",
		Text:    "Your code is 482913.",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(email.ID, email.Status) // msg_… queued
}

func ExampleEmails_Send_idempotencyKey() {
	client := postilon.NewClient(os.Getenv("POSTILON_API_KEY"))

	// A retry with the same key and body returns the original response instead of sending again.
	_, err := client.Emails.Send(context.Background(), &postilon.SendEmailParams{
		From:           "billing@acme.com",
		To:             []string{"jane@example.com"},
		Subject:        "Receipt for order #123",
		Text:           "Thanks.",
		IdempotencyKey: "receipt-order-123",
	})
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleEmails_Send_scheduledWithAttachment() {
	client := postilon.NewClient(os.Getenv("POSTILON_API_KEY"))
	pdf, err := os.ReadFile("invoice-123.pdf")
	if err != nil {
		log.Fatal(err)
	}

	at := time.Now().Add(24 * time.Hour)
	email, err := client.Emails.Send(context.Background(), &postilon.SendEmailParams{
		From:        "billing@acme.com",
		To:          []string{"jane@example.com"},
		Subject:     "Your invoice",
		Text:        "Your invoice is attached.",
		Attachments: []postilon.Attachment{{Filename: "invoice-123.pdf", ContentType: "application/pdf", Content: pdf}},
		ScheduledAt: &at,
	})
	if err != nil {
		log.Fatal(err)
	}
	// Until it is sent, a scheduled email can be cancelled.
	if _, err := client.Emails.Cancel(context.Background(), email.ID); err != nil {
		log.Fatal(err)
	}
}

func ExampleEmails_List() {
	client := postilon.NewClient(os.Getenv("POSTILON_API_KEY"))
	ctx := context.Background()

	params := &postilon.ListEmailsParams{Status: "bounced", Limit: 100}
	for {
		page, err := client.Emails.List(ctx, params)
		if err != nil {
			log.Fatal(err)
		}
		for _, email := range page.Data {
			fmt.Println(email.ID, email.To)
		}
		if !page.HasMore {
			break
		}
		params.Offset += page.Count
	}
}

func ExampleError() {
	client := postilon.NewClient(os.Getenv("POSTILON_API_KEY"))

	_, err := client.Emails.Send(context.Background(), &postilon.SendEmailParams{
		From:    "hello@acme.com",
		To:      []string{"jane@example.com"},
		Subject: "Hi",
		Text:    "Hi",
	})
	var perr *postilon.Error
	switch {
	case errors.As(err, &perr) && perr.Code == "rate_limit_exceeded":
		fmt.Println("retry at", time.Unix(perr.RateLimitReset, 0))
	case errors.As(err, &perr):
		fmt.Println(perr.Status, perr.Code, perr.Message) // 403 domain_not_verified …
	case err != nil:
		log.Fatal(err) // a network failure
	}
}

func ExampleDomains_Update() {
	client := postilon.NewClient(os.Getenv("POSTILON_API_KEY"))

	// Receive email on reply.acme.com; postilon.String("") turns inbound off again.
	domain, err := client.Domains.Update(context.Background(), "dom_…", &postilon.UpdateDomainParams{
		InboundDomain: postilon.String("reply.acme.com"),
	})
	if err != nil {
		log.Fatal(err)
	}
	r := domain.InboundRecord
	fmt.Println(r.Type, r.Name, r.Value, *r.Priority) // MX reply.acme.com inbound-smtp.us-east-1.amazonaws.com 10
}

func ExampleStreams_Create() {
	client := postilon.NewClient(os.Getenv("POSTILON_API_KEY"))
	ctx := context.Background()

	stream, err := client.Streams.Create(ctx, &postilon.CreateStreamParams{Name: "receipts", Description: "Order receipts"})
	if err != nil {
		log.Fatal(err)
	}
	_, err = client.Emails.Send(ctx, &postilon.SendEmailParams{
		From:    "billing@acme.com",
		To:      []string{"jane@example.com"},
		Subject: "Receipt for order #123",
		Text:    "Thanks.",
		Stream:  stream.Name,
	})
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleVerifyWebhookSignature() {
	secret := os.Getenv("POSTILON_WEBHOOK_SECRET")

	http.HandleFunc("/webhooks/postilon", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || !postilon.VerifyWebhookSignature(body, r.Header.Get("X-Postilon-Signature"), secret) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var event postilon.WebhookEvent
		if err := json.Unmarshal(body, &event); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch event.Type {
		case "email.bounced":
			var data postilon.EmailEventData
			_ = json.Unmarshal(event.Data, &data)
			log.Println(data.Recipient, "bounced")
		case "email.received":
			var data postilon.InboundEventData
			_ = json.Unmarshal(event.Data, &data)
			log.Println("reply from", data.From, "to", data.Recipient)
		case "inbox.email.received":
			var data postilon.InboxEventData
			_ = json.Unmarshal(event.Data, &data)
			log.Println("new message in", data.Thread.Subject)
		}
		w.WriteHeader(http.StatusOK)
	})
}

func ExampleVerifyWebhookSignature_tolerance() {
	// A delivery signed by the Postilon server in 2023: too old for the default 5 minutes.
	body := []byte(`{"type":"email.delivered"}`)
	header := "t=1700000000,v1=d4d4b7b21b35fef2e6cc16378126f64094d119127d0d71bd32b6d7ff75821fc8"

	fmt.Println(postilon.VerifyWebhookSignature(body, header, "whsec_test"))
	fmt.Println(postilon.VerifyWebhookSignature(body, header, "whsec_test", postilon.WithTolerance(100*365*24*time.Hour)))
	// Output:
	// false
	// true
}

func ExampleInbound_Raw() {
	client := postilon.NewClient(os.Getenv("POSTILON_API_KEY"))

	raw, err := client.Inbound.Raw(context.Background(), "inb_…")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d bytes\n", len(raw)) // parse it with net/mail.ReadMessage
}

func ExampleContacts_Create() {
	client := postilon.NewClient(os.Getenv("POSTILON_API_KEY"))

	contact, err := client.Contacts.Create(context.Background(), &postilon.CreateContactParams{
		Email:      "jane@example.com",
		FirstName:  "Jane",
		Properties: map[string]any{"plan": "pro"},
		Topics:     []postilon.TopicSubscription{{ID: "top_…", Subscription: "opt_in"}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(contact.ID)
}

func ExampleBroadcasts_Send() {
	client := postilon.NewClient(os.Getenv("POSTILON_API_KEY"))
	ctx := context.Background()

	b, err := client.Broadcasts.Create(ctx, &postilon.CreateBroadcastParams{
		Name:      "December news",
		From:      "Acme <news@acme.com>",
		Subject:   "What is new",
		SegmentID: "seg_…",
		HTML:      `<p>Hi {{ contact.first_name | "there" }}</p><p><a href="{{ unsubscribe_url }}">Unsubscribe</a></p>`,
	})
	if err != nil {
		log.Fatal(err)
	}
	// Schedule it for tomorrow; nil params send it now.
	at := time.Now().Add(24 * time.Hour)
	b, err = client.Broadcasts.Send(ctx, b.ID, &postilon.SendBroadcastParams{ScheduledAt: &at})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(b.Status) // scheduled
}

func ExampleEvents_Send() {
	client := postilon.NewClient(os.Getenv("POSTILON_API_KEY"))

	res, err := client.Events.Send(context.Background(), &postilon.SendEventParams{
		Event:   "user.created",
		Email:   "jane@example.com",
		Payload: map[string]any{"plan": "pro"},
		// The same key for the same event and contact starts nothing more for 24 hours.
		IdempotencyKey: "signup-usr_123",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(res.RunsStarted)
}

func ExampleInboxes_Reply() {
	client := postilon.NewClient(os.Getenv("POSTILON_API_KEY"))
	ctx := context.Background()
	inbox := "support@reply.acme.com"

	emails, err := client.Inboxes.ListThreadEmails(ctx, inbox, "thr_…")
	if err != nil {
		log.Fatal(err)
	}
	last := emails.Data[len(emails.Data)-1]
	sent, err := client.Inboxes.Reply(ctx, inbox, "thr_…", last.ID, &postilon.ReplyParams{
		Text:           "Thanks, we are on it.",
		IdempotencyKey: "reply-" + last.ID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sent.ID, sent.ThreadID)
}
