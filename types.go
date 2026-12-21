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
	// Subject is required unless a template is set.
	Subject string `json:"subject,omitempty"`
	HTML    string `json:"html,omitempty"`
	Text    string `json:"text,omitempty"`
	// ReplyTo is one address, or up to 10 separated by commas, as in
	// "help@acme.com, Ops <ops@acme.com>" (the form Email.ReplyTo has).
	ReplyTo string `json:"reply_to,omitempty"`
	// TemplateID renders the template's published version; it is the template's ID or alias.
	TemplateID string `json:"template_id,omitempty"`
	// Variables fills {{ variable }} placeholders. A template's number variable takes a string
	// that is a number, such as "19.90".
	Variables map[string]string `json:"variables,omitempty"`
	// Template is Resend's form of TemplateID and Variables; set one form or the other.
	Template    *TemplateRef `json:"template,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`
	// Headers are extra email headers, such as X-Entity-Ref-ID.
	Headers map[string]string `json:"headers,omitempty"`
	Tags    []Tag             `json:"tags,omitempty"`
	// ScheduledAt sends the email at this time instead of now.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	// Stream is the sending stream; empty means the API key's stream, else transactional.
	Stream string `json:"stream,omitempty"`
	// StoreContent set to false deletes the content right after sending instead of after 30 days.
	StoreContent *bool `json:"store_content,omitempty"`

	// IdempotencyKey is sent as the Idempotency-Key header, not in the body. A retry with the
	// same key and body returns the original response instead of sending again; the same key
	// with a different body fails with 409 idempotency_key_reused.
	IdempotencyKey string `json:"-"`
}

// TemplateRef is a template to send with, as Resend's template field: a Postilon template ID or
// alias and its variables.
type TemplateRef struct {
	// ID is the template's ID or its alias.
	ID        string            `json:"id"`
	Variables map[string]string `json:"variables,omitempty"`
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

// BatchEmail is one email of a batch, with its own recipient, variables and send time.
type BatchEmail struct {
	To        string            `json:"to"`
	Variables map[string]string `json:"variables,omitempty"`
	// ScheduledAt sends this email at this time instead of now.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

// SendBatchParams is the body of POST /v1/emails/batch.
type SendBatchParams struct {
	From string `json:"from"`
	// ReplyTo is one address, or up to 10 separated by commas, for every email.
	ReplyTo    string `json:"reply_to,omitempty"`
	Subject    string `json:"subject,omitempty"`
	HTML       string `json:"html,omitempty"`
	Text       string `json:"text,omitempty"`
	TemplateID string `json:"template_id,omitempty"`
	// Template is Resend's form of TemplateID, with only its ID: the variables go on each BatchEmail.
	Template *TemplateRef `json:"template,omitempty"`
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

// UpdateEmailParams is the body of PATCH /v1/emails/{id}, which reschedules a scheduled email.
type UpdateEmailParams struct {
	// ScheduledAt is the new time to send at, in the future.
	ScheduledAt time.Time `json:"scheduled_at"`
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
	// APIKeyID keeps emails sent with this API key, through the API or the SMTP relay.
	APIKeyID string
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

// Email is a sent email. Its content is deleted 30 days after it was created, or right after
// sending with StoreContent false;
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
	// MessageID is the Message-ID header recipients see, once sent.
	MessageID string `json:"message_id,omitempty"`
	// APIKeyID is the API key that sent it; empty for emails sent from the dashboard and
	// broadcasts.
	APIKeyID string `json:"api_key_id,omitempty"`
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
	// DNSProvider is who hosts the domain's DNS, such as Cloudflare or Route 53, detected from its
	// NS records (Other when not recognized); empty until detected.
	DNSProvider string     `json:"dns_provider"`
	VerifiedAt  *time.Time `json:"verified_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// CreateDomainParams is the body of POST /v1/domains.
type CreateDomainParams struct {
	DomainName string `json:"domain_name"`
	// CustomReturnPath is the return path's subdomain, as in Resend ("send" makes it
	// send.<domain>); empty means bounces. It cannot be changed once the domain is added.
	CustomReturnPath string `json:"custom_return_path,omitempty"`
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

// TrackingDomain is a domain's custom tracking subdomain, such as links.acme.com. Hostname is
// empty when the domain has none.
type TrackingDomain struct {
	DomainID string `json:"domain_id"`
	Hostname string `json:"hostname"`
	// Status is pending, active or failed. Until it is active, tracking uses track.postilon.com.
	Status    string     `json:"status"`
	Error     string     `json:"error,omitempty"`
	CheckedAt *time.Time `json:"checked_at"`
	CreatedAt time.Time  `json:"created_at"`
	// Record is the CNAME to add at the DNS provider, without a proxy.
	Record *DNSRecord `json:"record,omitempty"`
	// Available is false while Postilon cannot set up tracking subdomains.
	Available bool `json:"available"`
}

// SetTrackingDomainParams is the body of PUT /v1/domains/{id}/tracking.
type SetTrackingDomainParams struct {
	// Subdomain is one label, such as links for links.acme.com.
	Subdomain string `json:"subdomain"`
}

// Templates

// Template is a stored subject, HTML and text with {{ variable }} placeholders. Its fields are
// the draft; emails are sent with the version last published (Templates.Publish).
type Template struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Name        string `json:"name"`
	// Alias works wherever the template's ID does; nil for none.
	Alias           *string            `json:"alias"`
	SubjectTemplate string             `json:"subject_template"`
	HTMLTemplate    string             `json:"html_template"`
	TextTemplate    string             `json:"text_template"`
	Variables       []TemplateVariable `json:"variables"`
	// Design belongs to the dashboard's visual editor; null for a template written as HTML.
	Design json.RawMessage `json:"design"`
	// Status is draft until the template is first published, then published.
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at"`
	// HasUnpublishedVersions is whether the draft differs from the published version.
	HasUnpublishedVersions bool      `json:"has_unpublished_versions"`
	UpdatedAt              time.Time `json:"updated_at"`
	CreatedAt              time.Time `json:"created_at"`
}

// TemplateVariable is a variable a template declares. An email that leaves it out, or sends it
// empty, gets FallbackValue; one without a fallback must be given (422
// missing_template_variable), and a number variable takes a number (422
// invalid_template_variable).
type TemplateVariable struct {
	// Key is letters, digits and underscores, as in {{ order_id }}.
	Key string `json:"key"`
	// Type is string (also when empty) or number.
	Type string `json:"type,omitempty"`
	// FallbackValue is a string for a string variable, a number (float64 when decoded) for a
	// number variable, or nil for none.
	FallbackValue any `json:"fallback_value"`
}

// CreateTemplateParams is the body of POST /v1/templates. Name is required.
type CreateTemplateParams struct {
	Name string `json:"name"`
	// Alias is unique in the workspace (409 template_alias_taken): 1 to 64 lowercase letters,
	// digits, hyphens and underscores, such as reset-password.
	Alias           string `json:"alias,omitempty"`
	SubjectTemplate string `json:"subject_template,omitempty"`
	HTMLTemplate    string `json:"html_template,omitempty"`
	TextTemplate    string `json:"text_template,omitempty"`
	// Variables holds at most 50, each key once.
	Variables []TemplateVariable `json:"variables,omitempty"`
	// Design is the dashboard's visual editor's blocks and theme, as Template.Design returns them.
	Design json.RawMessage `json:"design,omitempty"`
}

// UpdateTemplateParams changes a template's draft. Empty fields keep their current value.
type UpdateTemplateParams struct {
	Name string `json:"name,omitempty"`
	// Alias replaces the alias; nil keeps it and a pointer to "" removes it.
	Alias           *string `json:"alias,omitempty"`
	SubjectTemplate string  `json:"subject_template,omitempty"`
	HTMLTemplate    string  `json:"html_template,omitempty"`
	TextTemplate    string  `json:"text_template,omitempty"`
	// Variables replaces the list; nil and empty keep it.
	Variables []TemplateVariable `json:"variables,omitempty"`
	// Design replaces the visual editor's design; nil keeps it, unless HTMLTemplate is set, and
	// json.RawMessage("null") makes it an HTML template.
	Design json.RawMessage `json:"design,omitempty"`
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
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	SizeBytes   int    `json:"size_bytes"`
	// Deprecated: files do not expire; they stay until deleted.
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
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
	Recipient string   `json:"recipient"`
	RemoteIP  string   `json:"remote_ip"`
	From      string   `json:"from"`
	To        []string `json:"to"`
	Cc        []string `json:"cc"`
	ReplyTo   string   `json:"reply_to"`
	Subject   string   `json:"subject"`
	MessageID string   `json:"message_id"`
	InReplyTo string   `json:"in_reply_to"`
	// InReplyToEmailID is your email this one answers, when Postilon sent it.
	InReplyToEmailID string `json:"in_reply_to_email_id,omitempty"`
	References       string `json:"references"`
	Text             string `json:"text"`
	HTML             string `json:"html"`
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
	SigningSecret string `json:"signing_secret"`
	// SubscribedEvents lists event types, or "*" for every type, including those added later.
	SubscribedEvents []string `json:"subscribed_events"`
	IsActive         bool     `json:"is_active"`
	// FailingSince is when the endpoint's current run of failed deliveries began; nil after a
	// 2xx. Postilon turns it off after three days.
	FailingSince *time.Time `json:"failing_since,omitempty"`
	// DisabledReason says why Postilon turned the endpoint off; empty while it is on or when a
	// member turned it off.
	DisabledReason string    `json:"disabled_reason,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// CreateWebhookParams is the body of POST /v1/webhooks.
type CreateWebhookParams struct {
	// URL must use HTTPS and be reachable from the internet.
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
	// SubscribedEvents, such as email.bounced or inbox.email.received; leave empty to receive
	// every type there is now, or list "*" to also receive those added later.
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
// InboundEventData for email.received, InboxEventData for the inbox.* events, and
// TestEventData for webhook.test.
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
	// InReplyToEmailID is your email this one answers, when Postilon sent it.
	InReplyToEmailID string `json:"in_reply_to_email_id,omitempty"`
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

// InboxEventData is the Data of an inbox event: inbox.created, inbox.updated, inbox.deleted,
// inbox.thread.created, inbox.email.received, inbox.email.sent, inbox.thread.folder.updated,
// inbox.thread.read.updated or inbox.thread.labels.updated. Each has Source and InboxID; the
// other fields are set by the events they concern.
type InboxEventData struct {
	// Source is api, dashboard, or system for mail received and sent.
	Source  string `json:"source"`
	InboxID string `json:"inbox_id"`
	// Inbox is set by inbox.created and inbox.updated.
	Inbox *Inbox `json:"inbox,omitempty"`
	// ThreadID and Thread, the thread as Inboxes.GetThread returns it right after the change, are
	// set by the thread and message events.
	ThreadID string       `json:"thread_id,omitempty"`
	Thread   *InboxThread `json:"thread,omitempty"`
	// EmailID and Email are set by inbox.thread.created, inbox.email.received and inbox.email.sent.
	EmailID string           `json:"email_id,omitempty"`
	Email   *InboxEventEmail `json:"email,omitempty"`
	// From and To are the folders of inbox.thread.folder.updated.
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	// Read is set by inbox.thread.read.updated.
	Read *bool `json:"read,omitempty"`
	// Added and Removed are the labels of inbox.thread.labels.updated.
	Added   []InboxLabel `json:"added,omitempty"`
	Removed []InboxLabel `json:"removed,omitempty"`
}

// InboxEventEmail is a thread's message as an inbox event carries it, without its HTML and text:
// read them with Inboxes.GetThreadEmail.
type InboxEventEmail struct {
	ID string `json:"id"`
	// Direction is inbound or outbound.
	Direction string   `json:"direction"`
	From      string   `json:"from"`
	To        []string `json:"to"`
	Cc        []string `json:"cc"`
	Bcc       []string `json:"bcc"`
	ReplyTo   []string `json:"reply_to"`
	Subject   string   `json:"subject"`
	// MessageID is empty for a sent email until Amazon SES has accepted it.
	MessageID   string            `json:"message_id"`
	Attachments []InboxAttachment `json:"attachments"`
	Read        bool              `json:"read"`
	ReceivedAt  time.Time         `json:"received_at"`
}

// TestEventData is the Data of webhook.test, sent by Webhooks.Test.
type TestEventData struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

// Inboxes

// Inbox is an address on an inbound domain whose mail is kept in threads.
type Inbox struct {
	Object       string `json:"object"`
	ID           string `json:"id"`
	DomainID     string `json:"domain_id"`
	EmailAddress string `json:"email_address"`
	Name         string `json:"name"`
	// FromName is the name recipients see on email the inbox sends.
	FromName string `json:"from_name"`
	// Receiving is false when the address is no longer on the domain's inbound domain.
	Receiving bool `json:"receiving"`
	// Unread is the number of threads in the inbox folder with an unread message.
	Unread       int        `json:"unread"`
	LastReceived *time.Time `json:"last_received"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// CreateInboxParams is the body of POST /v1/inboxes.
type CreateInboxParams struct {
	// EmailAddress must be on one of the workspace's inbound domains.
	EmailAddress string `json:"email_address"`
	// Name defaults to the address.
	Name     string `json:"name,omitempty"`
	FromName string `json:"from_name,omitempty"`
}

// UpdateInboxParams changes an inbox. Nil fields are left as they are; "" removes FromName.
type UpdateInboxParams struct {
	Name     *string `json:"name,omitempty"`
	FromName *string `json:"from_name,omitempty"`
}

// InboxLabel sorts an inbox's threads.
type InboxLabel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Color is #RRGGBB.
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateLabelParams is the body of POST /v1/inboxes/{inbox_id}/labels.
type CreateLabelParams struct {
	Name string `json:"name"`
	// Color is #RRGGBB, picked for you when empty.
	Color string `json:"color,omitempty"`
}

// UpdateLabelParams changes a label. Nil fields are left as they are.
type UpdateLabelParams struct {
	Name  *string `json:"name,omitempty"`
	Color *string `json:"color,omitempty"`
}

// InboxThread is a conversation in an inbox. From, To, HasAttachment, Snippet and ReceivedAt come
// from its latest message.
type InboxThread struct {
	Object  string `json:"object"`
	ID      string `json:"id"`
	InboxID string `json:"inbox_id"`
	Subject string `json:"subject"`
	// Folder is inbox, sent, archive, spam or trash.
	Folder        string       `json:"folder"`
	Labels        []InboxLabel `json:"labels"`
	Read          bool         `json:"read"`
	From          string       `json:"from"`
	To            []string     `json:"to"`
	EmailCount    int          `json:"email_count"`
	UnreadCount   int          `json:"unread_count"`
	HasAttachment bool         `json:"has_attachment"`
	Snippet       string       `json:"snippet"`
	ReceivedAt    time.Time    `json:"received_at"`
	CreatedAt     time.Time    `json:"created_at"`
}

// ListThreadsParams filters GET /v1/inboxes/{inbox_id}/threads. Limit defaults to 50 (at most 100).
type ListThreadsParams struct {
	Limit  int
	Offset int
	// Folders are inbox, sent, archive, spam or trash; empty means inbox, or inbox, archive and
	// sent with Labels.
	Folders []string
	// Labels keeps threads with any of these labels (lbl_…).
	Labels []string
	// Read keeps read (true) or unread (false) threads.
	Read *bool
	Q    string
}

// UpdateThreadParams changes a thread. Nil and empty fields are left as they are.
type UpdateThreadParams struct {
	Read *bool `json:"read,omitempty"`
	// Folder is inbox, archive, spam or trash.
	Folder string `json:"folder,omitempty"`
}

// InboxAttachment describes an attachment of a thread's message. Download a received one with
// Inbound.Attachment(ctx, message ID, Index).
type InboxAttachment struct {
	Index       int    `json:"index"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int    `json:"size,omitempty"`
}

// InboxMessage is a message of a thread: received (inb_…) or sent by the inbox (msg_…).
type InboxMessage struct {
	ID       string `json:"id"`
	ThreadID string `json:"thread_id"`
	// Direction is inbound or outbound.
	Direction   string            `json:"direction"`
	From        string            `json:"from"`
	To          []string          `json:"to"`
	Cc          []string          `json:"cc"`
	Bcc         []string          `json:"bcc"`
	ReplyTo     []string          `json:"reply_to"`
	Subject     string            `json:"subject"`
	MessageID   string            `json:"message_id"`
	HTML        string            `json:"html"`
	Text        string            `json:"text"`
	Attachments []InboxAttachment `json:"attachments"`
	Read        bool              `json:"read"`
	// Status is a sent message's delivery status, such as delivered.
	Status          string     `json:"status,omitempty"`
	ContentPurgedAt *time.Time `json:"content_purged_at,omitempty"`
	ReceivedAt      time.Time  `json:"received_at"`
}

// SendInboxEmailParams is the body of POST /v1/inboxes/{inbox_id}/emails.
type SendInboxEmailParams struct {
	To          []string     `json:"to"`
	Cc          []string     `json:"cc,omitempty"`
	Bcc         []string     `json:"bcc,omitempty"`
	Subject     string       `json:"subject"`
	HTML        string       `json:"html,omitempty"`
	Text        string       `json:"text,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`

	// IdempotencyKey is sent as the Idempotency-Key header, as for SendEmailParams.
	IdempotencyKey string `json:"-"`
}

// ReplyParams is the body of POST …/threads/{thread_id}/emails/{email_id}/reply. The subject
// defaults to Re: and the thread's.
type ReplyParams struct {
	Subject string   `json:"subject,omitempty"`
	HTML    string   `json:"html,omitempty"`
	Text    string   `json:"text,omitempty"`
	Cc      []string `json:"cc,omitempty"`
	Bcc     []string `json:"bcc,omitempty"`
	// ReplyAll also copies the message's other recipients.
	ReplyAll    bool         `json:"reply_all,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`

	// IdempotencyKey is sent as the Idempotency-Key header, as for SendEmailParams.
	IdempotencyKey string `json:"-"`
}

// InboxEmailResponse is the answer to Inboxes.SendEmail and Inboxes.Reply.
type InboxEmailResponse struct {
	SendEmailResponse
	ThreadID string `json:"thread_id"`
}

// Audience

// Contact is one email address in the Audience.
type Contact struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	// Unsubscribed stops every broadcast to the contact.
	Unsubscribed bool           `json:"unsubscribed"`
	Properties   map[string]any `json:"properties"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// SegmentRef names a segment to add a contact to.
type SegmentRef struct {
	ID string `json:"id"`
}

// TopicSubscription is a contact's choice for a topic.
type TopicSubscription struct {
	ID string `json:"id"`
	// Subscription is opt_in or opt_out.
	Subscription string `json:"subscription"`
}

// CreateContactParams is the body of POST /v1/contacts.
type CreateContactParams struct {
	Email        string `json:"email"`
	FirstName    string `json:"first_name,omitempty"`
	LastName     string `json:"last_name,omitempty"`
	Unsubscribed bool   `json:"unsubscribed,omitempty"`
	// Properties are values of the workspace's contact properties, such as {"plan": "pro"}.
	Properties map[string]any      `json:"properties,omitempty"`
	Segments   []SegmentRef        `json:"segments,omitempty"`
	Topics     []TopicSubscription `json:"topics,omitempty"`
}

// UpdateContactParams changes a contact. Nil and empty fields are left as they are.
type UpdateContactParams struct {
	FirstName    *string `json:"first_name,omitempty"`
	LastName     *string `json:"last_name,omitempty"`
	Unsubscribed *bool   `json:"unsubscribed,omitempty"`
	// Properties are merged into the contact's; a nil value removes one.
	Properties map[string]any      `json:"properties,omitempty"`
	Segments   []SegmentRef        `json:"segments,omitempty"`
	Topics     []TopicSubscription `json:"topics,omitempty"`
}

// ListContactsParams filters GET /v1/contacts.
type ListContactsParams struct {
	Limit  int
	Offset int
	// Q searches the address and names.
	Q string
	// SegmentID keeps one segment's contacts.
	SegmentID string
}

// ContactTopic is a contact's subscription to a topic: its own choice, else the topic's default.
type ContactTopic struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Subscription string `json:"subscription"`
}

// ImportColumnMap names the CSV column of each field. Properties maps a property key to a column.
type ImportColumnMap struct {
	Email        string            `json:"email"`
	FirstName    string            `json:"first_name,omitempty"`
	LastName     string            `json:"last_name,omitempty"`
	Unsubscribed string            `json:"unsubscribed,omitempty"`
	Properties   map[string]string `json:"properties,omitempty"`
}

// ImportContactsParams is a CSV import, sent as multipart/form-data.
type ImportContactsParams struct {
	// Filename defaults to contacts.csv.
	Filename string
	// Content is the CSV file, with a header row; up to 20 MB.
	Content []byte
	// ColumnMap names the columns to read. Without it, columns named email, first_name,
	// last_name, unsubscribed or a property key are read.
	ColumnMap *ImportColumnMap
	// OnConflict is upsert (update existing contacts, the default) or skip.
	OnConflict string
	Segments   []SegmentRef
	Topics     []TopicSubscription
}

// ContactImport is the result of a CSV import.
type ContactImport struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
	Status   string `json:"status"`
	Rows     int    `json:"rows"`
	Created  int    `json:"created"`
	Updated  int    `json:"updated"`
	// Skipped counts repeats, and existing contacts with OnConflict skip.
	Skipped int `json:"skipped"`
	// Invalid counts rows without a valid address or with a value of the wrong type.
	Invalid int `json:"invalid"`
	// Suppressed counts addresses that bounced, complained or unsubscribed.
	Suppressed int       `json:"suppressed"`
	CreatedAt  time.Time `json:"created_at"`
}

// ContactProperty is a field contacts can carry.
type ContactProperty struct {
	ID  string `json:"id"`
	Key string `json:"key"`
	// Type is string, number or boolean.
	Type string `json:"type"`
	// FallbackValue is used in broadcasts when a contact has no value; nil for none.
	FallbackValue any       `json:"fallback_value"`
	CreatedAt     time.Time `json:"created_at"`
}

// CreateContactPropertyParams is the body of POST /v1/contact-properties.
type CreateContactPropertyParams struct {
	// Key is 1 to 50 letters, digits or underscores.
	Key  string `json:"key"`
	Type string `json:"type"`
	// FallbackValue must be of Type.
	FallbackValue any `json:"fallback_value,omitempty"`
}

// UpdateContactPropertyParams is the body of PATCH /v1/contact-properties/{id}. A nil
// FallbackValue removes it.
type UpdateContactPropertyParams struct {
	FallbackValue any `json:"fallback_value"`
}

// Segment groups contacts to choose a broadcast's recipients.
type Segment struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	ContactCount int       `json:"contact_count"`
	CreatedAt    time.Time `json:"created_at"`
}

// SegmentParams is the body of POST /v1/segments and PATCH /v1/segments/{id}.
type SegmentParams struct {
	Name string `json:"name"`
}

// Topic is a kind of email contacts subscribe to or leave.
type Topic struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// DefaultSubscription is opt_in or opt_out.
	DefaultSubscription string `json:"default_subscription"`
	// Visibility is public (on every contact's preference page) or private.
	Visibility string    `json:"visibility"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreateTopicParams is the body of POST /v1/topics.
type CreateTopicParams struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// DefaultSubscription is opt_in or opt_out; it cannot change later.
	DefaultSubscription string `json:"default_subscription"`
	// Visibility defaults to private.
	Visibility string `json:"visibility,omitempty"`
}

// UpdateTopicParams changes a topic. Nil and empty fields are left as they are.
type UpdateTopicParams struct {
	Name        string  `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Visibility  string  `json:"visibility,omitempty"`
}

// MarketingUsage is the workspace's Marketing usage against its plan. A limit of -1 means none.
type MarketingUsage struct {
	Contacts      int `json:"contacts"`
	ContactsLimit int `json:"contacts_limit"`
	Segments      int `json:"segments"`
	SegmentsLimit int `json:"segments_limit"`
	Unsubscribed  int `json:"unsubscribed"`
	Properties    int `json:"properties"`
	Topics        int `json:"topics"`
	// EmailsThisMonth counts broadcast and automation emails this calendar month (UTC).
	EmailsThisMonth         int `json:"emails_this_month"`
	EmailsLimit             int `json:"emails_limit"`
	AutomationRunsThisMonth int `json:"automation_runs_this_month"`
	// CardSaved is whether a card is on file, which sending marketing email needs.
	CardSaved bool `json:"card_saved"`
	// Plan is free or a paid plan, such as contacts_5000.
	Plan string `json:"plan"`
	// Available is whether marketing email can be sent at all.
	Available bool `json:"available"`
}

// MarketingSettings holds the postal address every broadcast shows.
type MarketingSettings struct {
	PostalAddress string `json:"postal_address"`
}

// Broadcasts

// Broadcast is a marketing email to a segment.
type Broadcast struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	From        string `json:"from"`
	ReplyTo     string `json:"reply_to"`
	Subject     string `json:"subject"`
	PreviewText string `json:"preview_text"`
	SegmentID   string `json:"segment_id"`
	TopicID     string `json:"topic_id"`
	HTML        string `json:"html"`
	Text        string `json:"text"`
	// Design belongs to the dashboard's visual editor; null for HTML written by hand.
	Design json.RawMessage `json:"design"`
	// Status is draft, scheduled, sending, sent or canceled.
	Status string `json:"status"`
	// StatusReason says why a scheduled broadcast went back to draft unsent: card_required,
	// contacts_over_limit or marketing_limit_reached; empty otherwise.
	StatusReason string          `json:"status_reason"`
	ScheduledAt  *time.Time      `json:"scheduled_at"`
	SentAt       *time.Time      `json:"sent_at"`
	Recipients   int             `json:"recipients"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	Stats        *BroadcastStats `json:"stats,omitempty"`
}

// BroadcastStats counts a sent broadcast's emails by outcome.
type BroadcastStats struct {
	Recipients   int `json:"recipients"`
	Delivered    int `json:"delivered"`
	Opened       int `json:"opened"`
	Clicked      int `json:"clicked"`
	Bounced      int `json:"bounced"`
	Complained   int `json:"complained"`
	Unsubscribed int `json:"unsubscribed"`
	Failed       int `json:"failed"`
	Canceled     int `json:"canceled"`
}

// CreateBroadcastParams is the body of POST /v1/broadcasts. Content may use placeholders such as
// {{ contact.first_name | "there" }}, and must link to {{ unsubscribe_url }} to be sent.
type CreateBroadcastParams struct {
	Name        string `json:"name,omitempty"`
	From        string `json:"from,omitempty"`
	ReplyTo     string `json:"reply_to,omitempty"`
	Subject     string `json:"subject,omitempty"`
	PreviewText string `json:"preview_text,omitempty"`
	// SegmentID is required to send.
	SegmentID string `json:"segment_id,omitempty"`
	// TopicID sends only to contacts subscribed to the topic.
	TopicID string          `json:"topic_id,omitempty"`
	HTML    string          `json:"html,omitempty"`
	Text    string          `json:"text,omitempty"`
	Design  json.RawMessage `json:"design,omitempty"`
	// Send sends the broadcast at once, or at ScheduledAt, instead of keeping a draft.
	Send        bool       `json:"send,omitempty"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

// UpdateBroadcastParams changes a draft or scheduled broadcast. Nil fields are left as they are;
// a Design of null removes it.
type UpdateBroadcastParams struct {
	Name        *string         `json:"name,omitempty"`
	From        *string         `json:"from,omitempty"`
	ReplyTo     *string         `json:"reply_to,omitempty"`
	Subject     *string         `json:"subject,omitempty"`
	PreviewText *string         `json:"preview_text,omitempty"`
	SegmentID   *string         `json:"segment_id,omitempty"`
	TopicID     *string         `json:"topic_id,omitempty"`
	HTML        *string         `json:"html,omitempty"`
	Text        *string         `json:"text,omitempty"`
	Design      json.RawMessage `json:"design,omitempty"`
}

// SendBroadcastParams is the body of POST /v1/broadcasts/{id}/send.
type SendBroadcastParams struct {
	// ScheduledAt sends the broadcast at this time, up to 30 days ahead, instead of now.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

// CancelBroadcastResponse is the answer to Broadcasts.Cancel.
type CancelBroadcastResponse struct {
	Broadcast Broadcast `json:"broadcast"`
	// CanceledEmails counts the emails that were still waiting to go out.
	CanceledEmails int `json:"canceled_emails"`
}

// TestBroadcastParams is the body of POST /v1/broadcasts/{id}/test.
type TestBroadcastParams struct {
	// To holds 1 to 5 addresses.
	To []string `json:"to"`
}

// TestBroadcastResponse is the answer to Broadcasts.Test and Automations.TestStep.
type TestBroadcastResponse struct {
	Sent     int      `json:"sent"`
	EmailIDs []string `json:"email_ids"`
}

// BroadcastRecipient is one email of a broadcast.
type BroadcastRecipient struct {
	EmailID string     `json:"email_id"`
	To      string     `json:"to"`
	Status  string     `json:"status"`
	SentAt  *time.Time `json:"sent_at"`
}

// ListBroadcastRecipientsParams filters GET /v1/broadcasts/{id}/recipients.
type ListBroadcastRecipientsParams struct {
	Limit  int
	Offset int
	// Status is an email status, such as bounced.
	Status string
}

// Automations

// AutomationTrigger is what starts an automation's runs: Type event with EventName, segment
// with SegmentID, or property with Property.
type AutomationTrigger struct {
	Type      string `json:"type"`
	EventName string `json:"event_name,omitempty"`
	SegmentID string `json:"segment_id,omitempty"`
	Property  string `json:"property,omitempty"`
}

// AutomationStep is one step of an automation: Type send_email, delay, condition,
// wait_for_event, add_to_segment, contact_update, topic_update, skip_repeats or contact_delete,
// with its Config as JSON, such as {"duration": "3 days"} for a delay and {} for contact_delete.
// WaitForEventStepConfig, AddToSegmentStepConfig, ContactUpdateStepConfig, TopicUpdateStepConfig
// and SkipRepeatsStepConfig marshal into the others.
type AutomationStep struct {
	Key    string          `json:"key"`
	Type   string          `json:"type"`
	Config json.RawMessage `json:"config"`
	// Branches, on a condition only, sends the run on in one of two lists of steps instead of
	// ending it when the condition is not met. Such a condition is the last step of its list.
	Branches *AutomationStepBranches `json:"branches,omitempty"`
}

// AutomationStepBranches are a condition's two branches, nested at most 5 deep. The run ends at
// the end of the branch it took; an empty one ends it at once.
type AutomationStepBranches struct {
	ConditionMet    []AutomationStep `json:"condition_met"`
	ConditionNotMet []AutomationStep `json:"condition_not_met"`
}

// AddToSegmentStepConfig is the Config of an add_to_segment step: the contact joins the segment,
// and nothing happens when it is in it already.
type AddToSegmentStepConfig struct {
	SegmentID string `json:"segment_id"`
}

// ContactUpdateStepConfig is the Config of a contact_update step: the fields that are set change
// the contact as Contacts.Update does, at least one to activate. Each property must be defined,
// with a value of its type, or be an AutomationVariable. To set FirstName, LastName or
// Unsubscribed from a variable, marshal a map instead, such as
// map[string]any{"first_name": AutomationVariable{Var: "event.first_name"}}.
type ContactUpdateStepConfig struct {
	FirstName    *string `json:"first_name,omitempty"`
	LastName     *string `json:"last_name,omitempty"`
	Unsubscribed *bool   `json:"unsubscribed,omitempty"`
	// Properties are merged into the contact's; a nil value removes one.
	Properties map[string]any `json:"properties,omitempty"`
}

// AutomationVariable is a value read when the step runs: Var event.<field> from the triggering
// event, or contact.<field> from the contact. One without a value leaves the field as it is.
type AutomationVariable struct {
	Var string `json:"var"`
}

// WaitForEventStepConfig is the Config of a wait_for_event step: the run waits until the contact
// receives the custom event, or until Timeout, and goes on with the next step either way. The
// event's payload is kept on the run in WaitEvents, which later conditions read as
// wait_events.<event_name>[.<field>].
type WaitForEventStepConfig struct {
	EventName string `json:"event_name"`
	// Timeout is a duration as a delay takes, such as "3 days"; at most and by default "30 days".
	Timeout string `json:"timeout,omitempty"`
	// FilterRule is a condition the event must match: its event.<field> fields read the event
	// that arrives, contact.<field> the contact, and a {"var": "event.<field>"} value the event
	// that started the run.
	FilterRule json.RawMessage `json:"filter_rule,omitempty"`
}

// TopicUpdateStepConfig is the Config of a topic_update step: the contact opts in to or out of the
// topic.
type TopicUpdateStepConfig struct {
	TopicID string `json:"topic_id"`
	// Subscription is opt_in or opt_out.
	Subscription string `json:"subscription"`
}

// SkipRepeatsStepConfig is the Config of a skip_repeats step: the run ends (skipped, with
// StatusReason skip_repeats) when the contact already went through the step.
type SkipRepeatsStepConfig struct {
	// Skip is for (with Duration) or always (the last 180 days, runs it skipped included).
	Skip string `json:"skip"`
	// Duration, with for, is from 1 hour to 90 days, such as "7 days".
	Duration string `json:"duration,omitempty"`
}

// Automation sends marketing email when its trigger fires for a contact.
type Automation struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Status is draft, active or paused.
	Status  string            `json:"status"`
	Trigger AutomationTrigger `json:"trigger"`
	// Steps have an empty Config in Automations.List.
	Steps       []AutomationStep `json:"steps"`
	ActivatedAt *time.Time       `json:"activated_at"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
	// Stats is set by Automations.Get.
	Stats *AutomationStats `json:"stats,omitempty"`
}

// AutomationStats counts an automation's runs by status, and the emails it sent.
type AutomationStats struct {
	Runs          int `json:"runs"`
	Running       int `json:"running"`
	Completed     int `json:"completed"`
	Failed        int `json:"failed"`
	Canceled      int `json:"canceled"`
	Skipped       int `json:"skipped"`
	QuotaExceeded int `json:"quota_exceeded"`
	Emails        int `json:"emails"`
}

// CreateAutomationParams is the body of POST /v1/automations.
type CreateAutomationParams struct {
	Name    string             `json:"name,omitempty"`
	Trigger *AutomationTrigger `json:"trigger,omitempty"`
	Steps   []AutomationStep   `json:"steps,omitempty"`
	// Status active activates the automation at once; empty keeps a draft.
	Status string `json:"status,omitempty"`
}

// UpdateAutomationParams changes an automation. Nil and empty fields are left as they are.
type UpdateAutomationParams struct {
	Name    *string            `json:"name,omitempty"`
	Trigger *AutomationTrigger `json:"trigger,omitempty"`
	Steps   []AutomationStep   `json:"steps,omitempty"`
}

// ListAutomationsParams filters GET /v1/automations.
type ListAutomationsParams struct {
	Limit  int
	Offset int
	// Status is draft, active or paused.
	Status string
}

// AutomationRun is one contact going through an automation's steps.
type AutomationRun struct {
	ID           string `json:"id"`
	AutomationID string `json:"automation_id"`
	ContactID    string `json:"contact_id"`
	Email        string `json:"email"`
	// Status is running, completed, skipped, canceled, quota_exceeded or failed.
	Status string `json:"status"`
	// StatusReason is such as contact_deleted, skip_repeats, marketing_limit_reached,
	// card_required or internal_error.
	StatusReason string `json:"status_reason,omitempty"`
	// CurrentStep is the key of the step the run is at.
	CurrentStep string `json:"current_step"`
	// Payload is the triggering event's payload.
	Payload map[string]any      `json:"payload"`
	Steps   []AutomationRunStep `json:"steps"`
	// WaitEvents are the payloads of the events its wait_for_event steps received, by event name.
	WaitEvents  map[string]map[string]any `json:"wait_events"`
	NextRunAt   *time.Time                `json:"next_run_at"`
	StartedAt   time.Time                 `json:"started_at"`
	CompletedAt *time.Time                `json:"completed_at"`
	CreatedAt   time.Time                 `json:"created_at"`
	// RetryOf is the failed run this run retries; RetriedRunID the run that retries this one.
	RetryOf      string `json:"retry_of,omitempty"`
	RetriedRunID string `json:"retried_run_id,omitempty"`
}

// AutomationRunStep is one step a run went through.
type AutomationRunStep struct {
	Key  string `json:"key"`
	Type string `json:"type"`
	// Status is completed, skipped, waiting or failed.
	Status string `json:"status"`
	// Reason is such as contact_deleted, already_in_segment, no_change, segment_not_found,
	// topic_not_found, property_not_found, property_type_mismatch, skip_repeats, or received or
	// timed_out for a wait_for_event step.
	Reason string `json:"reason,omitempty"`
	// Branch is the branch a condition with branches took: condition_met or condition_not_met.
	Branch string `json:"branch,omitempty"`
	// EmailID is the email a send_email step sent.
	EmailID string `json:"email_id,omitempty"`
	// SegmentID is the segment an add_to_segment step added the contact to.
	SegmentID string `json:"segment_id,omitempty"`
	// Changes is what a contact_update step changed.
	Changes *ContactChanges `json:"changes,omitempty"`
	// TopicID and Subscription are the topic a topic_update step changed and what it set.
	TopicID      string `json:"topic_id,omitempty"`
	Subscription string `json:"subscription,omitempty"`
	// EventName is the event a wait_for_event step waits for, and Until when it stops waiting.
	EventName   string     `json:"event_name,omitempty"`
	Until       *time.Time `json:"until,omitempty"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

// ContactChanges is what a contact_update step changed: the new values of the fields that did.
type ContactChanges struct {
	FirstName    *string `json:"first_name,omitempty"`
	LastName     *string `json:"last_name,omitempty"`
	Unsubscribed *bool   `json:"unsubscribed,omitempty"`
	// Properties holds the properties that changed; a removed one is nil.
	Properties map[string]any `json:"properties,omitempty"`
}

// TestAutomationStepParams is the body of POST /v1/automations/{id}/steps/{step_key}/test.
type TestAutomationStepParams struct {
	// To holds 1 to 5 addresses.
	To []string `json:"to"`
	// Payload is a sample event for the {{ event.<field> }} placeholders.
	Payload map[string]any `json:"payload,omitempty"`
}

// ListAutomationRunsParams filters GET /v1/automations/{id}/runs.
type ListAutomationRunsParams struct {
	Limit  int
	Offset int
	// Status keeps runs with any of these statuses, such as running and failed.
	Status []string
}

// CustomEvent is an event automations can start on, such as user.created.
type CustomEvent struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Schema maps payload fields to string, number, boolean or date; nil for none.
	Schema         map[string]string `json:"schema"`
	Received30d    int               `json:"received_30d"`
	LastReceivedAt *time.Time        `json:"last_received_at"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

// CreateEventParams is the body of POST /v1/events.
type CreateEventParams struct {
	// Name is up to 100 letters, digits, ., :, - or _.
	Name   string            `json:"name"`
	Schema map[string]string `json:"schema,omitempty"`
}

// UpdateEventParams is the body of PATCH /v1/events/{id}. A nil Schema removes it.
type UpdateEventParams struct {
	Schema map[string]string `json:"schema"`
}

// SendEventParams is the body of POST /v1/events/send. Name the contact with Email or
// ContactID, not both.
type SendEventParams struct {
	Event     string         `json:"event"`
	Email     string         `json:"email,omitempty"`
	ContactID string         `json:"contact_id,omitempty"`
	Payload   map[string]any `json:"payload,omitempty"`

	// IdempotencyKey is sent as the Idempotency-Key header: for 24 hours, the same key for the same
	// event and contact starts nothing more.
	IdempotencyKey string `json:"-"`
}

// SendEventResponse is the answer to Events.Send.
type SendEventResponse struct {
	Object      string `json:"object"`
	Event       string `json:"event"`
	RunsStarted int    `json:"runs_started"`
}

// Analytics

// AnalyticsParams filters GET /v1/analytics. Days (default 30, at most 366) or From and To
// choose the range.
type AnalyticsParams struct {
	Days int
	// From and To are dates, YYYY-MM-DD.
	From string
	To   string
	// TZ is an IANA time zone, such as Asia/Jakarta; UTC when empty.
	TZ     string
	Status string
	// Source is api or smtp.
	Source string
	Stream string
	// Domain is the sender's domain, such as acme.com.
	Domain string
}

// AnalyticsCounts counts emails: Sent by the day they were created, the others by the day it
// happened, once per email.
type AnalyticsCounts struct {
	Sent       int `json:"sent"`
	Delivered  int `json:"delivered"`
	Opened     int `json:"opened"`
	Clicked    int `json:"clicked"`
	Bounced    int `json:"bounced"`
	Complained int `json:"complained"`
}

// AnalyticsDay is one day's counts.
type AnalyticsDay struct {
	// Date is YYYY-MM-DD.
	Date string `json:"date"`
	AnalyticsCounts
}

// AnalyticsRates are percentages: of emails sent, and opens and clicks of emails delivered.
type AnalyticsRates struct {
	DeliveryRate  float64 `json:"delivery_rate"`
	OpenRate      float64 `json:"open_rate"`
	ClickRate     float64 `json:"click_rate"`
	BounceRate    float64 `json:"bounce_rate"`
	ComplaintRate float64 `json:"complaint_rate"`
}

// DomainAnalytics is one sender domain's emails created in the range.
type DomainAnalytics struct {
	Domain     string `json:"domain"`
	Emails     int    `json:"emails"`
	Delivered  int    `json:"delivered"`
	Bounced    int    `json:"bounced"`
	Opened     int    `json:"opened"`
	Complained int    `json:"complained"`
	// Rates are in percent of Emails.
	Rates DomainRates `json:"rates"`
}

// DomainRates are a sender domain's outcomes in percent of its emails.
type DomainRates struct {
	Delivered  float64 `json:"delivered"`
	Bounced    float64 `json:"bounced"`
	Opened     float64 `json:"opened"`
	Complained float64 `json:"complained"`
}

// BounceCounts counts the emails that bounced in the range by Amazon SES's bounce type, and
// those not sent because a recipient was suppressed.
type BounceCounts struct {
	Permanent    int `json:"permanent"`
	Transient    int `json:"transient"`
	Undetermined int `json:"undetermined"`
	Suppressed   int `json:"suppressed"`
}

// AnalyticsReport is the answer to Analytics.Get.
type AnalyticsReport struct {
	From    string            `json:"from"`
	To      string            `json:"to"`
	TZ      string            `json:"tz"`
	Series  []AnalyticsDay    `json:"series"`
	Totals  AnalyticsCounts   `json:"totals"`
	Rates   AnalyticsRates    `json:"rates"`
	Domains []DomainAnalytics `json:"domains"`
	Bounces BounceCounts      `json:"bounces"`
}

// Workspace

// WorkspaceUsage is the answer to Workspaces.Usage.
type WorkspaceUsage struct {
	Domains int `json:"domains"`
	// DomainsLimit is 3 until the first top-up, -1 for no limit.
	DomainsLimit int `json:"domains_limit"`
	// APIRateLimit is the requests per second the workspace may make.
	APIRateLimit int `json:"api_rate_limit"`
	Members      int `json:"members"`
	// Invited counts pending invitations.
	Invited int `json:"invited"`
}

// API keys

// APIKey is an API key, without its secret.
type APIKey struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Name        string `json:"name"`
	// KeyPrefix is the key's first characters, to tell it apart.
	KeyPrefix string `json:"key_prefix"`
	// Scope is full_access or sending_access.
	Scope string `json:"scope"`
	// Environment is live or test.
	Environment string `json:"environment"`
	// DomainID, when set, is the only domain the key sends from.
	DomainID string `json:"domain_id,omitempty"`
	// Stream, when set, is the only stream the key sends in.
	Stream     string     `json:"stream,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	// Status is active, revoked or expired.
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateAPIKeyParams is the body of POST /v1/api-keys. Name is required.
type CreateAPIKeyParams struct {
	Name string `json:"name"`
	// Scope is full_access (the default) or sending_access, which can only call /v1/emails.
	Scope string `json:"scope,omitempty"`
	// Environment is live (the default) or test.
	Environment string `json:"environment,omitempty"`
	// ExpiresInDays is the days until the key expires, at most 3650; 0 never.
	ExpiresInDays int `json:"expires_in_days,omitempty"`
	// DomainID limits the key to sending from this domain.
	DomainID string `json:"domain_id,omitempty"`
	// Stream limits the key to sending in this stream.
	Stream string `json:"stream,omitempty"`
}

// CreateAPIKeyResponse is the answer to APIKeys.Create.
type CreateAPIKeyResponse struct {
	APIKey APIKey `json:"api_key"`
	// Token is the key itself (ps_live_… or ps_test_…), returned only this once.
	Token string `json:"token"`
}

// Credits

// CreditsParams changes GET /v1/credits.
type CreditsParams struct {
	// TZ is an IANA time zone for the months of MonthlyUsage, such as Asia/Jakarta; UTC when empty.
	TZ string
}

// CreditsSummary is the workspace's credit balance, the answer to Credits.Get.
type CreditsSummary struct {
	CreditBalance int `json:"credit_balance"`
	// NextExpiry is the next unused credits to expire (credits last 90 days), or nil.
	NextExpiry *CreditExpiry `json:"next_expiry"`
	// LiveSent24h counts the live recipients sent in the last 24 hours.
	LiveSent24h int `json:"live_sent_24h"`
	// MonthlyUsage is the credits used per month, the last 12 months with any use, newest first.
	MonthlyUsage []MonthUsage `json:"monthly_usage"`
}

// CreditExpiry is when credits expire, and how many.
type CreditExpiry struct {
	At      time.Time `json:"at"`
	Credits int       `json:"credits"`
}

// MonthUsage is the credits used in one month.
type MonthUsage struct {
	// Month is YYYY-MM.
	Month   string `json:"month"`
	Credits int    `json:"credits"`
}

// CreditLedgerEntry is one change of the credit balance.
type CreditLedgerEntry struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	// Amount is positive when credits were added, negative when they were used.
	Amount       int `json:"amount"`
	BalanceAfter int `json:"balance_after"`
	// TransactionType is signup_bonus, topup, auto_recharge, usage, refund or another type.
	TransactionType string `json:"transaction_type"`
	Description     string `json:"description"`
	// ExpiresAt is when the credits this entry added expire.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}
