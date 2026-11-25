package postilon

import (
	"encoding/json"
	"time"
)

// Request and response shapes of the Postilon API (https://postilon.com/docs/api). JSON names
// are the API's own. Optional request fields are left out when they are zero.

// Bool returns a pointer to v, for optional fields such as UpdateDomainParams.OpenTrackingEnabled.
func Bool(v bool) *bool { return &v }

// String returns a pointer to v, for optional fields such as UpdateDomainParams.InboundDomain.
func String(v string) *string { return &v }

// ListParams pages through a list, newest first. Limit defaults to 100 (at most 1000).
type ListParams struct {
	Limit  int
	Offset int
}

// List is one page of a list. Ask for the next with Offset + Count while HasMore is true.
type List[T any] struct {
	Object string `json:"object"`
	Data   []T    `json:"data"`
	// Count is the number of items in this page.
	Count int `json:"count"`
	// Total is the number of items that match in all.
	Total   int  `json:"total"`
	HasMore bool `json:"has_more"`
}

// Emails

// Tag is returned in webhook events for the email.
type Tag struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Attachment is a file sent with an email: either Content (sent in Base64), or the FileID of a
// file uploaded with Files.Upload. ContentID shows it inline in the HTML as cid:<ContentID>.
type Attachment struct {
	Filename    string `json:"filename,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	Content     []byte `json:"content,omitempty"`
	FileID      string `json:"file_id,omitempty"`
	ContentID   string `json:"content_id,omitempty"`
}

// SendEmailParams is the body of POST /v1/emails.
type SendEmailParams struct {
	// From is hello@acme.com or Acme <hello@acme.com>. With a live key, the domain must be verified.
	From string   `json:"from"`
	To   []string `json:"to"`
	Cc   []string `json:"cc,omitempty"`
	Bcc  []string `json:"bcc,omitempty"`
	// Subject is required unless TemplateID is set.
	Subject    string `json:"subject,omitempty"`
	HTML       string `json:"html,omitempty"`
	Text       string `json:"text,omitempty"`
	ReplyTo    string `json:"reply_to,omitempty"`
	TemplateID string `json:"template_id,omitempty"`
	// Variables fills {{ variable }} placeholders.
	Variables   map[string]string `json:"variables,omitempty"`
	Attachments []Attachment      `json:"attachments,omitempty"`
	// Headers are extra email headers, such as X-Entity-Ref-ID.
	Headers map[string]string `json:"headers,omitempty"`
	Tags    []Tag             `json:"tags,omitempty"`
	// ScheduledAt sends the email at this time instead of now.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	// Stream is the sending stream; empty means the API key's stream, else transactional.
	Stream string `json:"stream,omitempty"`

	// IdempotencyKey is sent as the Idempotency-Key header, not in the body. A retry with the
	// same key and body returns the original response instead of sending again; the same key
	// with a different body fails with 409 idempotency_key_reused.
	IdempotencyKey string `json:"-"`
}

// SendEmailResponse is the answer to Emails.Send.
type SendEmailResponse struct {
	ID string `json:"id"`
	// Status is queued or scheduled.
	Status string   `json:"status"`
	From   string   `json:"from"`
	To     []string `json:"to"`
	// Environment is live or test.
	Environment string     `json:"environment"`
	CreditsUsed int        `json:"credits_used"`
	ScheduledAt *time.Time `json:"scheduled_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// BatchEmail is one email of a batch, with its own recipient and variables.
type BatchEmail struct {
	To        string            `json:"to"`
	Variables map[string]string `json:"variables,omitempty"`
}

// SendBatchParams is the body of POST /v1/emails/batch.
type SendBatchParams struct {
	From       string `json:"from"`
	Subject    string `json:"subject,omitempty"`
	HTML       string `json:"html,omitempty"`
	Text       string `json:"text,omitempty"`
	TemplateID string `json:"template_id,omitempty"`
	// Stream is the sending stream of the whole batch; empty means the API key's stream, else
	// transactional.
	Stream string `json:"stream,omitempty"`
	// Batch holds 1 to 100 emails.
	Batch []BatchEmail `json:"batch"`
}

// SendBatchResponse lists the emails a batch queued.
type SendBatchResponse struct {
	Object string        `json:"object"`
	Count  int           `json:"count"`
	Data   []BatchResult `json:"data"`
}

// BatchResult is one email a batch queued.
type BatchResult struct {
	ID     string `json:"id"`
	To     string `json:"to"`
	Status string `json:"status"`
}

// ListEmailsParams filters GET /v1/emails.
type ListEmailsParams struct {
	Limit  int
	Offset int
	// Status is an email status, such as bounced.
	Status string
	// Q searches the subject, ID, sender and recipients.
	Q string
	// Source is api or smtp.
	Source string
	// Days keeps emails created in the last N days.
	Days int
	// Stream keeps emails sent in this stream.
	Stream string
}

// EmailEvent is something that happened to an email, such as email.delivered.
type EmailEvent struct {
	ID         string            `json:"id"`
	EmailID    string            `json:"email_id"`
	EventType  string            `json:"event_type"`
	Recipient  string            `json:"recipient"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	OccurredAt time.Time         `json:"occurred_at"`
}

// Email is a sent email. Its content is deleted 30 days after it was created;
// ContentPurgedAt then says when.
type Email struct {
	ID          string            `json:"id"`
	WorkspaceID string            `json:"workspace_id"`
	From        string            `json:"from"`
	To          []string          `json:"to"`
	Cc          []string          `json:"cc,omitempty"`
	Bcc         []string          `json:"bcc,omitempty"`
	ReplyTo     string            `json:"reply_to,omitempty"`
	Subject     string            `json:"subject"`
	HTML        string            `json:"html,omitempty"`
	Text        string            `json:"text,omitempty"`
	Attachments []Attachment      `json:"attachments,omitempty"`
	Variables   map[string]string `json:"variables,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	TemplateID  string            `json:"template_id,omitempty"`
	Tags        []Tag             `json:"tags,omitempty"`
	// Status is scheduled, queued, sent, delivered, opened, clicked, bounced, complained,
	// suppressed, failed or canceled.
	Status string `json:"status"`
	// Environment is live or test.
	Environment string `json:"environment"`
	// Transport is rest_api, rest_api_batch or smtp_relay.
	Transport string `json:"transport"`
	// Stream is the sending stream, such as transactional.
	Stream string `json:"stream"`
	// Source is api or smtp; empty in the answer to Emails.Cancel.
	Source          string       `json:"source,omitempty"`
	CreditsUsed     int          `json:"credits_used"`
	DKIMSigned      bool         `json:"dkim_signed"`
	Events          []EmailEvent `json:"events"`
	ScheduledAt     *time.Time   `json:"scheduled_at,omitempty"`
	SentAt          *time.Time   `json:"sent_at,omitempty"`
	DeliveredAt     *time.Time   `json:"delivered_at,omitempty"`
	CreatedAt       time.Time    `json:"created_at"`
	ContentPurgedAt *time.Time   `json:"content_purged_at,omitempty"`
}

// Domains

// DNSRecord is a record a domain needs at its DNS provider.
type DNSRecord struct {
	Type     string `json:"type"`
	Name     string `json:"name"`
	Value    string `json:"value"`
	Priority *int   `json:"priority,omitempty"`
	Purpose  string `json:"purpose"`
	// Status is pending or verified.
	Status string `json:"status"`
	// Required is false for a recommended record (DMARC), which is not needed to verify the domain.
	Required bool `json:"required"`
}

// Domain is a sending domain.
type Domain struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	DomainName  string `json:"domain_name"`
	// Status is pending, verified or failed.
	Status               string      `json:"status"`
	DKIMSelector         string      `json:"dkim_selector"`
	DKIMPublicKey        string      `json:"dkim_public_key"`
	DMARCRecord          string      `json:"dmarc_record"`
	ReturnPathDomain     string      `json:"return_path_domain"`
	DNSRecords           []DNSRecord `json:"dns_records"`
	OpenTrackingEnabled  bool        `json:"open_tracking_enabled"`
	ClickTrackingEnabled bool        `json:"click_tracking_enabled"`
	// InboundDomain is the domain (or its subdomain) that receives email; empty while inbound is off.
	InboundDomain string `json:"inbound_domain"`
	// InboundRecord is the MX record the inbound domain needs; set on a single domain while
	// inbound is on.
	InboundRecord *DNSRecord `json:"inbound_record,omitempty"`
	VerifiedAt    *time.Time `json:"verified_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// CreateDomainParams is the body of POST /v1/domains.
type CreateDomainParams struct {
	DomainName string `json:"domain_name"`
}

// UpdateDomainParams changes a domain. Nil fields are left as they are.
type UpdateDomainParams struct {
	OpenTrackingEnabled  *bool `json:"open_tracking_enabled,omitempty"`
	ClickTrackingEnabled *bool `json:"click_tracking_enabled,omitempty"`
	// InboundDomain receives email on this domain or a subdomain of it; "" turns inbound off.
	InboundDomain *string `json:"inbound_domain,omitempty"`
}

// DomainVerification is the answer to Domains.Verify.
type DomainVerification struct {
	Domain          Domain          `json:"domain"`
	DNSVerification DNSVerification `json:"dns_verification"`
}

// DNSVerification says which of a domain's records were found in DNS.
type DNSVerification struct {
	DNSLookupPerformed   bool   `json:"dns_lookup_performed"`
	DKIMHost             string `json:"dkim_host"`
	DKIMFoundInDNS       bool   `json:"dkim_found_in_dns"`
	ReturnPathFoundInDNS bool   `json:"return_path_found_in_dns"`
	DMARCFoundInDNS      bool   `json:"dmarc_found_in_dns"`
	// InboundMXFoundInDNS is set while inbound is on.
	InboundMXFoundInDNS *bool `json:"inbound_mx_found_in_dns,omitempty"`
	// Mode is verified or pending_dns_propagation.
	Mode string `json:"mode"`
}

// Templates

// Template is a stored subject, HTML and text with {{ variable }} placeholders.
type Template struct {
	ID              string `json:"id"`
	WorkspaceID     string `json:"workspace_id"`
	Name            string `json:"name"`
	SubjectTemplate string `json:"subject_template"`
	HTMLTemplate    string `json:"html_template"`
	TextTemplate    string `json:"text_template"`
	// Variables are the variable names the template uses, for reference.
	Variables []string  `json:"variables"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateTemplateParams is the body of POST /v1/templates. Name is required.
type CreateTemplateParams struct {
	Name            string   `json:"name"`
	SubjectTemplate string   `json:"subject_template,omitempty"`
	HTMLTemplate    string   `json:"html_template,omitempty"`
	TextTemplate    string   `json:"text_template,omitempty"`
	Variables       []string `json:"variables,omitempty"`
}

// UpdateTemplateParams changes a template. Empty fields keep their current value.
type UpdateTemplateParams struct {
	Name            string   `json:"name,omitempty"`
	SubjectTemplate string   `json:"subject_template,omitempty"`
	HTMLTemplate    string   `json:"html_template,omitempty"`
	TextTemplate    string   `json:"text_template,omitempty"`
	Variables       []string `json:"variables,omitempty"`
}

// Files

// UploadFileParams is the body of POST /v1/files. Content is sent in Base64.
type UploadFileParams struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type,omitempty"`
	Content     []byte `json:"content"`
}

// File is an uploaded attachment, to send as Attachment{FileID: file.ID}.
type File struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	Filename    string    `json:"filename"`
	ContentType string    `json:"content_type"`
	SizeBytes   int       `json:"size_bytes"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
}

// Suppressions

// Suppression is an address Postilon does not send to.
type Suppression struct {
	ID           string `json:"id"`
	WorkspaceID  string `json:"workspace_id"`
	EmailAddress string `json:"email_address"`
	// Reason is hard_bounce, complaint, unsubscribe or manual.
	Reason string `json:"reason"`
	// Stream is the stream the address is suppressed in; empty means every stream.
	Stream        string    `json:"stream,omitempty"`
	SourceEmailID string    `json:"source_email_id,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

// CreateSuppressionParams is the body of POST /v1/suppressions.
type CreateSuppressionParams struct {
	EmailAddress string `json:"email_address"`
	// Reason defaults to manual.
	Reason string `json:"reason,omitempty"`
	// Stream suppresses the address in one stream only; empty means every stream.
	Stream string `json:"stream,omitempty"`
}

// Streams

// DefaultStream is the stream every workspace has. It cannot be changed or deleted.
const DefaultStream = "transactional"

// Stream separates part of a workspace's email, with its own stats and suppressions.
type Stream struct {
	// Name is 1 to 32 lowercase letters, digits or hyphens, not starting with a hyphen. It never
	// changes.
	Name        string `json:"name"`
	Description string `json:"description"`
	// Default is true for the transactional stream.
	Default   bool      `json:"default"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateStreamParams is the body of POST /v1/streams.
type CreateStreamParams struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// UpdateStreamParams is the body of PATCH /v1/streams/{name}. An empty Description clears it.
type UpdateStreamParams struct {
	Description string `json:"description"`
}

// Inbound

// InboundAttachment describes an attachment of a received email; download it with
// Inbound.Attachment.
type InboundAttachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	// Size is in bytes.
	Size int `json:"size"`
	// ContentID is set for an inline image the HTML shows as cid:<ContentID>.
	ContentID string `json:"content_id,omitempty"`
}

// InboundEmail is an email received on an inbound domain, one per recipient. Its content is
// deleted 30 days after it arrived; ContentPurgedAt then says when.
type InboundEmail struct {
	ID           string `json:"id"`
	WorkspaceID  string `json:"workspace_id"`
	DomainID     string `json:"domain_id"`
	EnvelopeFrom string `json:"envelope_from"`
	// Recipient is the address it was delivered to.
	Recipient  string   `json:"recipient"`
	RemoteIP   string   `json:"remote_ip"`
	From       string   `json:"from"`
	To         []string `json:"to"`
	Cc         []string `json:"cc"`
	ReplyTo    string   `json:"reply_to"`
	Subject    string   `json:"subject"`
	MessageID  string   `json:"message_id"`
	InReplyTo  string   `json:"in_reply_to"`
	References string   `json:"references"`
	Text       string   `json:"text"`
	HTML       string   `json:"html"`
	// Headers is only set by Inbound.Get.
	Headers     map[string][]string `json:"headers,omitempty"`
	Attachments []InboundAttachment `json:"attachments"`
	SizeBytes   int                 `json:"size_bytes"`
	// SPF, DKIM and DMARC are pass, fail, softfail, neutral, none, temperror or permerror.
	SPF   string `json:"spf"`
	DKIM  string `json:"dkim"`
	DMARC string `json:"dmarc"`
	// Spam is true when the sender's domain failed DMARC and asks receivers to quarantine or
	// reject it.
	Spam            bool       `json:"spam"`
	CreditsUsed     int        `json:"credits_used"`
	ContentPurgedAt *time.Time `json:"content_purged_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// ListInboundParams filters GET /v1/inbound.
type ListInboundParams struct {
	Limit  int
	Offset int
	// Q searches the subject, sender and recipient.
	Q string
}

// Webhooks

// Webhook is an endpoint Postilon posts events to.
type Webhook struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	URL         string `json:"url"`
	Description string `json:"description"`
	// SigningSecret (whsec_…) is the key for VerifyWebhookSignature.
	SigningSecret    string    `json:"signing_secret"`
	SubscribedEvents []string  `json:"subscribed_events"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
}

// CreateWebhookParams is the body of POST /v1/webhooks.
type CreateWebhookParams struct {
	// URL must use HTTPS and be reachable from the internet.
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
	// SubscribedEvents, such as email.bounced; leave empty to receive every event.
	SubscribedEvents []string `json:"subscribed_events,omitempty"`
}

// UpdateWebhookParams changes a webhook. Nil and empty fields are left as they are.
type UpdateWebhookParams struct {
	URL              *string  `json:"url,omitempty"`
	Description      *string  `json:"description,omitempty"`
	SubscribedEvents []string `json:"subscribed_events,omitempty"`
	IsActive         *bool    `json:"is_active,omitempty"`
}

// WebhookDelivery is one attempt to deliver an event, retried until it succeeds or fails.
type WebhookDelivery struct {
	ID          string `json:"id"`
	WebhookID   string `json:"webhook_id"`
	WorkspaceID string `json:"workspace_id"`
	URL         string `json:"url"`
	EventType   string `json:"event_type"`
	// Payload is the JSON body that was sent.
	Payload        string `json:"payload"`
	Signature      string `json:"signature"`
	ResponseStatus int    `json:"response_status"`
	AttemptCount   int    `json:"attempt_count"`
	// Status is pending, delivered or failed.
	Status        string     `json:"status"`
	NextAttemptAt *time.Time `json:"next_attempt_at,omitempty"`
	LastError     string     `json:"last_error,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// ListWebhookDeliveriesParams filters GET /v1/webhooks/deliveries.
type ListWebhookDeliveriesParams struct {
	Limit  int
	Offset int
	// WebhookID keeps the deliveries of one endpoint.
	WebhookID string
}

// WebhookEvent is the JSON body Postilon posts to a webhook endpoint. Decode Data by Type:
// EmailEventData for email.sent, email.delivered and the other email events,
// InboundEventData for email.received, and TestEventData for webhook.test.
type WebhookEvent struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"`
	CreatedAt   time.Time       `json:"created_at"`
	WorkspaceID string          `json:"workspace_id"`
	Data        json.RawMessage `json:"data"`
}

// EmailEventData is the Data of an email event.
type EmailEventData struct {
	EmailID   string            `json:"email_id"`
	From      string            `json:"from"`
	To        []string          `json:"to"`
	Subject   string            `json:"subject"`
	Recipient string            `json:"recipient"`
	Status    string            `json:"status"`
	Metadata  map[string]string `json:"metadata"`
	Tags      []Tag             `json:"tags"`
	Stream    string            `json:"stream"`
}

// InboundEventData is the Data of email.received.
type InboundEventData struct {
	InboundID string   `json:"inbound_id"`
	From      string   `json:"from"`
	To        []string `json:"to"`
	Cc        []string `json:"cc"`
	ReplyTo   string   `json:"reply_to"`
	Recipient string   `json:"recipient"`
	Subject   string   `json:"subject"`
	MessageID string   `json:"message_id"`
	InReplyTo string   `json:"in_reply_to"`
	// Text and HTML are empty, with BodyTruncated, when together they exceed 256 KB.
	Text          string              `json:"text"`
	HTML          string              `json:"html"`
	BodyTruncated bool                `json:"body_truncated"`
	Attachments   []InboundAttachment `json:"attachments"`
	Auth          InboundAuth         `json:"auth"`
	Spam          bool                `json:"spam"`
	ReceivedAt    time.Time           `json:"received_at"`
}

// InboundAuth holds the SPF, DKIM and DMARC results of a received email.
type InboundAuth struct {
	SPF   string `json:"spf"`
	DKIM  string `json:"dkim"`
	DMARC string `json:"dmarc"`
}

// TestEventData is the Data of webhook.test, sent by Webhooks.Test.
type TestEventData struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}
