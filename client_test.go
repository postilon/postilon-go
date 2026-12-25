package postilon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

const testKey = "ps_test_abc123"

// call is one request the fake API received.
type call struct {
	Method     string
	RequestURI string
	Path       string
	Query      url.Values
	Header     http.Header
	Body       []byte
}

// fakeAPI is a local HTTP server that records each request and answers with respond(call).
type fakeAPI struct {
	*httptest.Server
	mu      sync.Mutex
	calls   []call
	respond func(call) (int, http.Header, string)
}

func newFakeAPI(t *testing.T) *fakeAPI {
	t.Helper()
	api := &fakeAPI{respond: func(call) (int, http.Header, string) { return 200, nil, `{"ok":true}` }}
	api.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		c := call{Method: r.Method, RequestURI: r.RequestURI, Path: r.URL.Path, Query: r.URL.Query(), Header: r.Header, Body: body}
		api.mu.Lock()
		api.calls = append(api.calls, c)
		respond := api.respond
		api.mu.Unlock()
		status, header, out := respond(c)
		if header == nil {
			w.Header().Set("Content-Type", "application/json")
		}
		for k, v := range header {
			w.Header()[k] = v
		}
		w.WriteHeader(status)
		io.WriteString(w, out)
	}))
	t.Cleanup(api.Close)
	return api
}

func (api *fakeAPI) setRespond(respond func(call) (int, http.Header, string)) {
	api.mu.Lock()
	defer api.mu.Unlock()
	api.respond = respond
}

func (api *fakeAPI) answer(status int, body string) {
	api.setRespond(func(call) (int, http.Header, string) { return status, nil, body })
}

func (api *fakeAPI) only(t *testing.T) call {
	t.Helper()
	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.calls) != 1 {
		t.Fatalf("got %d requests, want 1", len(api.calls))
	}
	c := api.calls[0]
	api.calls = nil
	return c
}

func (api *fakeAPI) client(opts ...Option) *Client {
	return NewClient(testKey, append([]Option{WithBaseURL(api.URL + "/")}, opts...)...)
}

func TestSendBatchOptions(t *testing.T) {
	api := newFakeAPI(t)
	api.answer(202, `{"object":"batch_result","count":0,"data":[],"errors":[{"index":0,"code":"validation_error","message":"m"}]}`)
	options := SendBatchOptions{IdempotencyKey: "batch-1", Validation: BatchValidationPermissive}
	for name, send := range map[string]func(...SendBatchOptions) (*SendBatchResponse, error){
		"SendBatch": func(o ...SendBatchOptions) (*SendBatchResponse, error) {
			return api.client().Emails.SendBatch(context.Background(), &SendBatchParams{From: "a@acme.com", Batch: []BatchEmail{{To: "b"}}}, o...)
		},
		"SendBatchEmails": func(o ...SendBatchOptions) (*SendBatchResponse, error) {
			return api.client().Emails.SendBatchEmails(context.Background(), []SendEmailParams{{From: "a@acme.com", To: []string{"b"}}}, o...)
		},
	} {
		res, err := send(options)
		if err != nil || len(res.Errors) != 1 || res.Errors[0] != (BatchError{Index: 0, Code: "validation_error", Message: "m"}) {
			t.Fatalf("%s: %+v %v", name, res, err)
		}
		if h := api.only(t).Header; h.Get("X-Batch-Validation") != "permissive" || h.Get("Idempotency-Key") != "batch-1" {
			t.Errorf("%s: headers %v", name, h)
		}
		if _, err := send(); err != nil {
			t.Fatal(err)
		}
		if h := api.only(t).Header; h.Get("X-Batch-Validation") != "" || h.Get("Idempotency-Key") != "" {
			t.Errorf("%s without options: headers %v", name, h)
		}
	}
}

// sameJSON reports whether two JSON documents hold the same values, whatever their key order.
func sameJSON(t *testing.T, got, want []byte) bool {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatalf("invalid JSON %s: %v", got, err)
	}
	if err := json.Unmarshal(want, &w); err != nil {
		t.Fatalf("invalid JSON %s: %v", want, err)
	}
	return reflect.DeepEqual(g, w)
}

// Responses as the server writes them, with every field set, so that decoding and encoding
// them again gives the same JSON only when every field and JSON name is right.
const (
	sendResponseJSON = `{"id":"msg_1","status":"queued","from":"Acme <hello@acme.com>","to":["jane@example.com"],"environment":"test","credits_used":0,"scheduled_at":null,"created_at":"2026-10-25T10:00:00Z"}`
	batchJSON        = `{"object":"batch_result","count":1,"data":[{"id":"msg_1","to":"b@example.com","status":"queued"}]}`
	emailJSON        = `{"id":"msg_1","workspace_id":"ws_1","from":"Acme <hello@acme.com>","to":["jane@example.com"],"cc":["cc@example.com"],"bcc":["bcc@example.com"],"reply_to":"support@acme.com","subject":"Receipt","html":"<p>Hi</p>","text":"Hi","attachments":[{"filename":"a.pdf","content_type":"application/pdf","content":"JVBERi0="},{"file_id":"file_1","filename":"logo.png","content_type":"image/png","content_id":"logo"}],"variables":{"name":"Jane"},"headers":{"X-Entity-Ref-ID":"order-123"},"template_id":"tmpl_1","tags":[{"name":"category","value":"receipt"}],"status":"delivered","stream":"receipts","environment":"live","transport":"rest_api","source":"api","credits_used":1,"dkim_signed":true,"events":[{"id":"evt_1","email_id":"msg_1","event_type":"email.delivered","recipient":"jane@example.com","metadata":{"mx":"mx.example.com"},"occurred_at":"2026-10-25T10:00:03Z"}],"scheduled_at":"2026-10-25T09:00:00Z","sent_at":"2026-10-25T10:00:01Z","delivered_at":"2026-10-25T10:00:03Z","created_at":"2026-10-25T08:00:00Z","content_purged_at":"2026-11-24T08:00:00Z","api_key_id":"key_1","open_tracking":false,"click_tracking":true}`
	domainJSON       = `{"id":"dom_1","workspace_id":"ws_1","domain_name":"acme.com","status":"verified","dkim_selector":"postilon","dkim_public_key":"MIIB","dmarc_record":"v=DMARC1; p=none","return_path_domain":"bounces.acme.com","dns_records":[{"type":"TXT","name":"postilon._domainkey.acme.com","value":"v=DKIM1; k=rsa; p=MIIB","purpose":"dkim","status":"verified","required":true},{"type":"TXT","name":"_dmarc.acme.com","value":"v=DMARC1; p=none","purpose":"dmarc","status":"pending","required":false}],"open_tracking_enabled":true,"click_tracking_enabled":false,"tls":"opportunistic","inbound_domain":"reply.acme.com","dns_provider":"Cloudflare","inbound_record":{"type":"MX","name":"reply.acme.com","value":"inbound-smtp.us-east-1.amazonaws.com","priority":10,"purpose":"inbound","status":"pending","required":false},"dkim_missing_since":"2026-12-20T09:00:00Z","verified_at":"2026-10-25T10:00:00Z","created_at":"2026-10-25T09:00:00Z"}`
	verificationJSON = `{"domain":` + domainJSON + `,"dns_verification":{"dns_lookup_performed":true,"dkim_host":"postilon._domainkey.acme.com","dkim_found_in_dns":true,"return_path_found_in_dns":true,"dmarc_found_in_dns":false,"inbound_mx_found_in_dns":false,"mode":"verified","problems":[{"record":"dkim","code":"value_cut","message":"The value is cut off."}]}}`
	templateJSON     = `{"id":"tmpl_1","workspace_id":"ws_1","type":"template","name":"Welcome","alias":"welcome","folder":"Onboarding","subject_template":"Hi {{ name }}","html_template":"<p>Hi {{ name }}</p>","text_template":"Hi {{ name }}","variables":[{"key":"name","type":"string","fallback_value":"there"},{"key":"total","type":"number","fallback_value":19.9},{"key":"code","type":"string","fallback_value":null}],"design":{"blocks":[]},"translations":[{"language":"id","subject_template":"Halo {{ name }}","html_template":"<p>Halo</p>","text_template":"Halo","design":null}],"layout_id":"tmpl_2","status":"published","published_at":"2026-10-26T08:00:00Z","has_unpublished_versions":true,"updated_at":"2026-10-26T09:00:00Z","created_at":"2026-10-25T09:00:00Z"}`
	fileJSON         = `{"id":"file_1","workspace_id":"ws_1","filename":"a.pdf","content_type":"application/pdf","size_bytes":5,"expires_at":"2026-11-25T09:00:00Z","created_at":"2026-10-25T09:00:00Z"}`
	suppressionJSON  = `{"id":"sup_1","workspace_id":"ws_1","email_address":"jane@example.com","reason":"complaint","stream":"marketing","source_email_id":"msg_1","created_at":"2026-10-25T09:00:00Z"}`
	webhookJSON      = `{"id":"wh_1","workspace_id":"ws_1","url":"https://acme.com/hook","description":"Bounces","signing_secret":"whsec_abc","subscribed_events":["email.bounced"],"is_active":false,"batch":true,"header_names":["DD-API-KEY"],"streams":["receipts"],"failing_since":"2026-12-18T03:02:30Z","disabled_reason":"Every delivery since December 18, 2026 03:02 UTC failed (the last: endpoint answered HTTP 429), so Postilon turned this endpoint off.","created_at":"2026-10-25T09:00:00Z"}`
	deliveryJSON     = `{"id":"whd_1","webhook_id":"wh_1","workspace_id":"ws_1","url":"https://acme.com/hook","event_type":"webhook.test","payload":"{\"type\":\"webhook.test\"}","signature":"t=1761386403,v1=00","response_status":500,"attempt_count":2,"status":"pending","next_attempt_at":"2026-10-25T09:02:00Z","last_error":"HTTP 500","created_at":"2026-10-25T09:00:00Z"}`
	inboundJSON      = `{"id":"inb_1","workspace_id":"ws_1","domain_id":"dom_1","envelope_from":"jane@example.com","recipient":"support@reply.acme.com","remote_ip":"203.0.113.5","from":"Jane <jane@example.com>","to":["support@reply.acme.com"],"cc":["team@reply.acme.com"],"reply_to":"jane@example.com","subject":"Re: Receipt","message_id":"<a@example.com>","in_reply_to":"<msg_1@acme.com>","references":"<msg_1@acme.com>","text":"Thanks","html":"<p>Thanks</p>","headers":{"Subject":["Re: Receipt"]},"attachments":[{"filename":"logo.png","content_type":"image/png","size":48213,"content_id":"logo"}],"size_bytes":51234,"spf":"pass","dkim":"pass","dmarc":"fail","spam":true,"credits_used":1,"content_purged_at":"2026-11-26T09:00:00Z","created_at":"2026-10-27T09:00:00Z"}`
	streamJSON       = `{"name":"receipts","description":"Order receipts","default":false,"created_at":"2026-11-05T09:00:00Z"}`
	streamsJSON      = `{"object":"list","data":[{"name":"transactional","description":"Email that names no stream.","default":true,"created_at":"2026-10-01T09:00:00Z"},` + streamJSON + `],"count":2,"total":2,"has_more":false}`
	eventTypesJSON   = `{"data":["email.sent","email.delivered","email.opened","email.clicked","email.bounced","email.complained","email.failed","email.received"]}`
	deletedJSON      = `{"deleted":true}`
)

// Responses of the Audience, Broadcasts, Automations, Inboxes, tracking and analytics endpoints,
// with every field set.
const (
	trackingJSON        = `{"domain_id":"dom_1","hostname":"links.acme.com","status":"failed","error":"CAA forbids issuance","checked_at":"2026-12-01T09:05:00Z","created_at":"2026-12-01T09:00:00Z","record":{"type":"CNAME","name":"links.acme.com","value":"tracking.postilon.com","status":"","purpose":"","required":true},"available":true}`
	inboxJSON           = `{"object":"inbox","id":"ibx_1","domain_id":"dom_1","email_address":"support@reply.acme.com","name":"Support","from_name":"Acme Support","receiving":true,"unread":2,"last_received":"2026-12-01T09:00:00Z","created_at":"2026-11-30T09:00:00Z","updated_at":"2026-12-01T09:00:00Z"}`
	labelJSON           = `{"id":"lbl_1","name":"Billing","color":"#1f6feb","created_at":"2026-11-30T09:00:00Z"}`
	threadJSON          = `{"object":"inbox_thread","id":"thr_1","inbox_id":"ibx_1","subject":"Refund","folder":"inbox","labels":[` + labelJSON + `],"read":false,"assignee_email":"ann@acme.com","from":"Jane <jane@example.com>","to":["support@reply.acme.com"],"email_count":2,"unread_count":1,"has_attachment":true,"snippet":"Hi, I would like","received_at":"2026-12-01T09:00:00Z","created_at":"2026-11-30T09:00:00Z"}`
	draftJSON           = `{"object":"inbox_draft","id":"drf_1","inbox_id":"ibx_1","type":"reply","thread_id":"thr_1","reply_to_email_id":"inb_1","reply_all":true,"to":["jane@example.com"],"cc":[],"bcc":[],"subject":"Re: Refund","html":"","text":"On it.","attachments":[{"id":"att_1","filename":"a.txt","content_type":"text/plain","size_bytes":2}],"created_at":"2026-12-01T09:00:00Z","updated_at":"2026-12-01T09:05:00Z","updated_by_email":"ann@acme.com"}`
	inboxMessageJSON    = `{"id":"inb_1","thread_id":"thr_1","direction":"inbound","from":"Jane <jane@example.com>","to":["support@reply.acme.com"],"cc":["team@reply.acme.com"],"bcc":[],"reply_to":["jane@example.com"],"subject":"Refund","message_id":"<a@example.com>","html":"<p>Hi</p>","text":"Hi","attachments":[{"index":0,"filename":"r.pdf","content_type":"application/pdf","size":1234}],"read":true,"forwarded_email_id":"inb_0","status":"delivered","content_purged_at":"2026-12-31T09:00:00Z","received_at":"2026-12-01T09:00:00Z"}`
	inboxEmailJSON      = `{"id":"msg_2","status":"queued","from":"\"Acme Support\" <support@reply.acme.com>","to":["jane@example.com"],"environment":"live","credits_used":1,"scheduled_at":null,"created_at":"2026-12-01T10:00:00Z","thread_id":"thr_1"}`
	contactJSON         = `{"id":"con_1","email":"jane@example.com","first_name":"Jane","last_name":"Doe","language":"id","unsubscribed":false,"properties":{"plan":"pro","seats":5},"created_at":"2026-11-01T09:00:00Z","updated_at":"2026-11-02T09:00:00Z","last_opened_at":"2026-11-03T09:00:00Z","last_clicked_at":null}`
	segmentJSON         = `{"id":"seg_1","name":"Customers","contact_count":42,"created_at":"2026-11-01T09:00:00Z","conditions":{"type":"rule","field":"contact.properties.plan","operator":"eq","value":"pro"}}`
	topicJSON           = `{"id":"top_1","name":"Product news","description":"Monthly","default_subscription":"opt_in","visibility":"public","created_at":"2026-11-01T09:00:00Z"}`
	forwardingRuleJSON  = `{"id":"fwd_1","workspace_id":"ws_1","domain_id":"dom_1","recipient":"support@reply.acme.com","from_contains":"@stripe.com","subject_contains":"","header_name":"List-Id","header_contains":"news","regex":false,"forward_to":["team@acme.com"],"webhook_id":"wh_1","enabled":true,"receiving":true,"created_at":"2026-12-22T09:00:00Z","updated_at":"2026-12-22T09:00:00Z"}`
	formJSON            = `{"id":"frm_1","name":"Newsletter","status":"active","title":"Subscribe","description":"Monthly","fields":[{"key":"email","label":"Email address","type":"string","required":true}],"button_label":"Subscribe","success_message":"Thanks","redirect_url":"https://acme.com/thanks","segment_ids":["seg_1"],"topic_ids":["top_1"],"double_opt_in":true,"check_addresses":true,"turnstile":{"site_key":"0x4AAA"},"domain":"acme.com","confirmation":{"from":"news@acme.com","template_id":"tmpl_1","subject":"Confirm","text":"Please confirm","button_label":"Confirm","pending_message":"Check your inbox"},"page":{"image_url":"https://acme.com/hero.png","sections":[{"type":"faq","title":"Questions","items":[{"title":"Is it free?","text":"Yes."}]}],"links":[{"label":"Privacy","url":"https://acme.com/privacy"}],"meta_description":"Monthly news","indexed":true},"url":"https://api.postilon.com/f/frm_1","signups":12,"pending":3,"created_at":"2026-11-01T09:00:00Z","updated_at":"2026-11-02T09:00:00Z"}`
	submissionJSON      = `{"email":"jane@example.com","fields":{"first_name":"Jane"},"status":"confirmed","contact_id":"con_1","submitted_at":"2026-11-01T09:00:00Z","confirmed_at":"2026-11-01T09:05:00Z"}`
	contactTopicJSON    = `{"id":"top_1","name":"Product news","description":"Monthly","subscription":"opt_out"}`
	contactConsentJSON  = `{"subscription":"opt_in","topic_id":"top_1","topic_name":"News","source":"api","source_id":"key_1","consent":{"place":"Checkout","text":"Send me news","given_at":"2026-12-01T10:00:00Z"},"created_at":"2026-12-01T10:00:01Z"}`
	propertyJSON        = `{"id":"prop_1","key":"plan","type":"string","fallback_value":"free","created_at":"2026-11-01T09:00:00Z"}`
	importJSON          = `{"id":"imp_1","filename":"list.csv","status":"completed","rows":10,"created":6,"updated":2,"skipped":1,"invalid":1,"suppressed":0,"created_at":"2026-11-01T09:00:00Z"}`
	membershipJSON      = `{"contact":"jane@example.com","segment_id":"seg_1","member":true}`
	usageJSON           = `{"contacts":120,"contacts_limit":1000,"segments":2,"segments_limit":3,"unsubscribed":4,"properties":1,"topics":2,"emails_this_month":300,"emails_limit":10000,"automation_runs_this_month":7,"card_saved":true,"plan":"free","available":true}`
	settingsJSON        = `{"postal_address":"Acme Inc., Jl. Sudirman 1, Jakarta","contact_limit":{"emails":3,"days":7}}`
	broadcastJSON       = `{"id":"bc_1","name":"December news","from":"Acme <news@acme.com>","reply_to":"hello@acme.com","subject":"What is new","preview_text":"Three things","segment_id":"seg_1","topic_id":"top_1","html":"<a href=\"{{ unsubscribe_url }}\">Unsubscribe</a>","text":"","design":{"blocks":[]},"status":"draft","status_reason":"card_required","ab_test":{"subject":"Or this?","preview_text":"","html":"<p>B</p>","text":"","design":null,"more_versions":[{"from":"Ann <ann@acme.com>"}],"sample_percent":40,"metric":"clicked","wait_hours":2,"winner_at":"2026-12-24T04:00:00Z","winner":"b","stats":{"a":{"recipients":8,"delivered":8,"opened":4,"machine_opened":1,"clicked":1,"bounced":0,"complained":0,"unsubscribed":0,"failed":0,"canceled":0,"limited":0},"b":{"recipients":8,"delivered":7,"opened":5,"machine_opened":1,"clicked":3,"bounced":1,"complained":0,"unsubscribed":0,"failed":0,"canceled":0,"limited":0}},"result":{"leader":"b","confidence":61.5,"significant":false}},"translations":[{"language":"id","subject":"Kabar Desember"}],"best_time":true,"scheduled_at":"2026-12-24T02:00:00Z","sent_at":null,"recipients":40,"created_at":"2026-12-01T09:00:00Z","updated_at":"2026-12-02T09:00:00Z","approval":{"status":"approved","requested_by":"ann@acme.com","requested_at":"2026-12-02T10:00:00Z","approved_by":"bob@acme.com","approved_at":"2026-12-02T11:00:00Z"},"stats":{"recipients":40,"delivered":38,"opened":20,"machine_opened":1,"clicked":5,"bounced":1,"complained":0,"unsubscribed":1,"failed":1,"canceled":0,"limited":0}}`
	recipientJSON       = `{"email_id":"msg_3","to":"jane@example.com","status":"delivered","sent_at":"2026-12-24T02:00:05Z"}`
	cancelJSON          = `{"broadcast":` + broadcastJSON + `,"canceled_emails":3}`
	broadcastTestJSON   = `{"sent":2,"email_ids":["msg_4","msg_5"]}`
	automationJSON      = `{"id":"aut_1","name":"Welcome series","status":"active","trigger":{"type":"event","event_name":"user.created"},"steps":[{"key":"is_pro","type":"condition","config":{"type":"rule","field":"event.plan","operator":"eq","value":"pro"},"branches":{"condition_met":[{"key":"pro_welcome","type":"send_email","config":{"from":"hello@acme.com","subject":"Welcome to Pro","html":"<p>Hi</p>"}}],"condition_not_met":[{"key":"wait","type":"delay","config":{"duration":"3 days"}},{"key":"has_plan","type":"condition","config":{"type":"rule","field":"contact.plan","operator":"exists"},"branches":{"condition_met":[],"condition_not_met":[]}}]}}],"exit_events":[{"event_name":"order.paid","filter_rule":{"type":"rule","field":"event.cart_id","operator":"exists"}}],"exit_condition":{"type":"rule","field":"contact.plan","operator":"eq","value":"pro"},"goal":{"event_name":"order.paid"},"activated_at":"2026-12-01T09:00:00Z","created_at":"2026-11-30T09:00:00Z","updated_at":"2026-12-01T09:00:00Z","stats":{"runs":10,"running":2,"completed":6,"failed":1,"canceled":0,"skipped":1,"quota_exceeded":0,"exited":0,"emails":12,"goal_reached":1}}`
	runJSON             = `{"id":"run_1","automation_id":"aut_1","contact_id":"con_1","email":"jane@example.com","status":"failed","status_reason":"step_failed","current_step":"welcome","payload":{"plan":"pro"},"steps":[{"key":"is_pro","type":"condition","status":"completed","branch":"condition_met","started_at":"2026-12-01T09:00:00Z","completed_at":"2026-12-01T09:00:00Z"},{"key":"welcome","type":"send_email","status":"failed","reason":"domain_not_verified","email_id":"msg_6","started_at":"2026-12-01T09:00:00Z","completed_at":"2026-12-01T09:00:01Z"}],"wait_events":{},"goal_at":null,"next_run_at":null,"started_at":"2026-12-01T09:00:00Z","completed_at":"2026-12-01T09:00:01Z","created_at":"2026-12-01T09:00:00Z","retried_run_id":"run_2"}`
	customEventJSON     = `{"id":"cev_1","name":"user.created","schema":{"plan":"string"},"received_30d":12,"last_received_at":"2026-12-01T09:00:00Z","created_at":"2026-11-01T09:00:00Z","updated_at":"2026-11-02T09:00:00Z"}`
	sendEventJSON       = `{"object":"event","event":"user.created","runs_started":1}`
	analyticsDayJSON    = `{"date":"2026-12-01","sent":10,"delivered":9,"opened":4,"machine_opened":1,"clicked":1,"bounced":1,"complained":0}`
	analyticsReportJSON = `{"from":"2026-12-01","to":"2026-12-01","tz":"Asia/Jakarta","series":[` + analyticsDayJSON + `],"totals":{"sent":10,"delivered":9,"opened":4,"machine_opened":1,"clicked":1,"bounced":1,"complained":0},"rates":{"delivery_rate":90,"open_rate":44.4,"click_rate":11.1,"bounce_rate":10,"complaint_rate":0},"domains":[{"domain":"acme.com","emails":10,"delivered":9,"bounced":1,"opened":4,"complained":0,"rates":{"delivered":90,"bounced":10,"opened":40,"complained":0}}],"providers":[{"provider":"gmail","recipients":10,"delivered":9,"bounced":1,"opened":4,"complained":0,"rates":{"delivered":90,"bounced":10,"opened":40,"complained":0}}],"tags":[{"name":"category","value":"receipt","emails":10,"delivered":9,"bounced":1,"opened":4,"clicked":1,"complained":0,"rates":{"delivered":90,"bounced":10,"opened":40,"clicked":10,"complained":0}}],"templates":[{"template_id":"tmpl_1","name":"Receipt","emails":10,"delivered":9,"bounced":1,"opened":4,"clicked":1,"complained":0,"rates":{"delivered":90,"bounced":10,"opened":40,"clicked":10,"complained":0}}],"links":[{"url":"https://acme.com/orders","clicks":3,"emails":1}],"bounces":{"permanent":1,"transient":0,"undetermined":0,"suppressed":2}}`
)

// Responses of the API key, credits and workspace endpoints, with every field set.
const (
	apiKeyJSON         = `{"id":"key_1","workspace_id":"ws_1","name":"Billing service","key_prefix":"ps_live_AbCdEfGh...","scope":"sending_access","environment":"live","domain_id":"dom_1","stream":"receipts","last_used_at":"2026-12-02T09:00:00Z","expires_at":"2027-03-01T09:00:00Z","revoked_at":"2026-12-03T09:00:00Z","status":"revoked","created_at":"2026-12-01T09:00:00Z"}`
	createdAPIKeyJSON  = `{"api_key":` + apiKeyJSON + `,"token":"ps_live_AbCdEfGhIjKlMnOpQrStUvWxYz012345"}`
	creditsJSON        = `{"plan":{"id":"pro_30k","next":"free","ends_at":"2027-01-01T09:00:00Z","emails":30000,"used":50,"resets_at":"2027-01-01T09:00:00Z","unpaid_since":"2026-12-02T09:00:00Z"},"credit_balance":2950,"next_expiry":{"at":"2027-03-01T09:00:00Z","credits":2950},"live_sent_24h":50,"monthly_usage":[{"month":"2026-12","credits":50}]}`
	ledgerEntryJSON    = `{"id":"cl_1","workspace_id":"ws_1","amount":3000,"balance_after":3000,"transaction_type":"signup_bonus","description":"Welcome bonus","expires_at":"2027-03-01T09:00:00Z","created_at":"2026-12-01T09:00:00Z"}`
	workspaceUsageJSON = `{"domains":2,"domains_limit":3,"api_rate_limit":100,"members":3,"invited":1}`
)

func listJSON(item string) string {
	return `{"object":"list","data":[` + item + `],"count":1,"total":3,"has_more":true}`
}

func TestSendEmail(t *testing.T) {
	api := newFakeAPI(t)
	api.answer(202, sendResponseJSON)
	scheduled := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)
	params := &SendEmailParams{
		From:        "Acme <hello@acme.com>",
		To:          []string{"jane@example.com"},
		Cc:          []string{"cc@example.com"},
		Bcc:         []string{"bcc@example.com"},
		ReplyTo:     "support@acme.com",
		Subject:     "Receipt",
		HTML:        "<p>Grüße 🎉</p>",
		Text:        "Hi",
		Headers:     map[string]string{"X-Entity-Ref-ID": "order-123"},
		Tags:        []Tag{{Name: "category", Value: "receipt"}},
		TemplateID:  "tmpl_1",
		Variables:   map[string]string{"name": "Jane"},
		ScheduledAt: &scheduled,
		Stream:      "receipts",
		Attachments: []Attachment{
			{Filename: "a.pdf", ContentType: "application/pdf", Content: []byte("%PDF-")},
			{FileID: "file_1"},
			{Filename: "logo.png", ContentType: "image/png", Content: []byte{0x89, 'P', 'N', 'G'}, ContentID: "logo"},
		},
		IdempotencyKey: "receipt-order-123",
	}

	res, err := api.client().Emails.Send(context.Background(), params)
	if err != nil {
		t.Fatal(err)
	}

	c := api.only(t)
	if c.Method != "POST" || c.RequestURI != "/v1/emails" {
		t.Errorf("request = %s %s", c.Method, c.RequestURI)
	}
	for name, want := range map[string]string{
		"Authorization":   "Bearer " + testKey,
		"Content-Type":    "application/json",
		"Accept":          "application/json",
		"Idempotency-Key": "receipt-order-123",
		"User-Agent":      "postilon-go/1.26.0",
	} {
		if got := c.Header.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	wantBody := `{
		"from": "Acme <hello@acme.com>",
		"to": ["jane@example.com"],
		"cc": ["cc@example.com"],
		"bcc": ["bcc@example.com"],
		"reply_to": "support@acme.com",
		"subject": "Receipt",
		"html": "<p>Grüße 🎉</p>",
		"text": "Hi",
		"headers": {"X-Entity-Ref-ID": "order-123"},
		"tags": [{"name": "category", "value": "receipt"}],
		"template_id": "tmpl_1",
		"variables": {"name": "Jane"},
		"scheduled_at": "2026-11-01T09:00:00Z",
		"stream": "receipts",
		"attachments": [
			{"filename": "a.pdf", "content_type": "application/pdf", "content": "JVBERi0="},
			{"file_id": "file_1"},
			{"filename": "logo.png", "content_type": "image/png", "content": "iVBORw==", "content_id": "logo"}
		]
	}`
	if !sameJSON(t, c.Body, []byte(wantBody)) {
		t.Errorf("body = %s", c.Body)
	}

	want := &SendEmailResponse{
		ID: "msg_1", Status: "queued", From: "Acme <hello@acme.com>", To: []string{"jane@example.com"},
		Environment: "test", CreatedAt: time.Date(2026, 10, 25, 10, 0, 0, 0, time.UTC),
	}
	if !reflect.DeepEqual(res, want) {
		t.Errorf("response = %+v, want %+v", res, want)
	}
}

func TestSendEmailMinimal(t *testing.T) {
	api := newFakeAPI(t)
	api.answer(202, sendResponseJSON)
	_, err := api.client().Emails.Send(context.Background(), &SendEmailParams{From: "a@acme.com", To: []string{"b@example.com"}, Subject: "s"})
	if err != nil {
		t.Fatal(err)
	}
	c := api.only(t)
	if _, ok := c.Header["Idempotency-Key"]; ok {
		t.Error("Idempotency-Key sent without a key")
	}
	if !sameJSON(t, c.Body, []byte(`{"from":"a@acme.com","to":["b@example.com"],"subject":"s"}`)) {
		t.Errorf("body = %s", c.Body)
	}
}

func TestListQueryAndNoBodyOnGet(t *testing.T) {
	api := newFakeAPI(t)
	api.answer(200, listJSON(emailJSON))
	page, err := api.client().Emails.List(context.Background(), &ListEmailsParams{Status: "bounced", Q: "jane", Source: "api", Days: 7, Stream: "receipts", APIKeyID: "key_1", Limit: 50, Offset: 100})
	if err != nil {
		t.Fatal(err)
	}
	c := api.only(t)
	if c.Method != "GET" || c.Path != "/v1/emails" || len(c.Body) != 0 || c.Header.Get("Content-Type") != "" {
		t.Errorf("request = %s %s, body %q, Content-Type %q", c.Method, c.Path, c.Body, c.Header.Get("Content-Type"))
	}
	want := url.Values{"status": {"bounced"}, "q": {"jane"}, "source": {"api"}, "days": {"7"}, "stream": {"receipts"}, "api_key_id": {"key_1"}, "limit": {"50"}, "offset": {"100"}}
	if !reflect.DeepEqual(c.Query, want) {
		t.Errorf("query = %v, want %v", c.Query, want)
	}
	if page.Count != 1 || page.Total != 3 || !page.HasMore || page.Object != "list" || len(page.Data) != 1 || page.Data[0].ID != "msg_1" {
		t.Errorf("page = %+v", page)
	}
}

func TestOmitsUnsetQueryParameters(t *testing.T) {
	api := newFakeAPI(t)
	client := api.client()
	if _, err := client.Webhooks.ListDeliveries(context.Background(), &ListWebhookDeliveriesParams{Limit: 10}); err != nil {
		t.Fatal(err)
	}
	if got := api.only(t).RequestURI; got != "/v1/webhooks/deliveries?limit=10" {
		t.Errorf("request URI = %s", got)
	}
	if _, err := client.Emails.List(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if got := api.only(t).RequestURI; got != "/v1/emails" {
		t.Errorf("request URI = %s", got)
	}
}

func TestEncodesIDs(t *testing.T) {
	api := newFakeAPI(t)
	if _, err := api.client().Emails.Get(context.Background(), "msg_a/b?c"); err != nil {
		t.Fatal(err)
	}
	if got := api.only(t).RequestURI; got != "/v1/emails/msg_a%2Fb%3Fc" {
		t.Errorf("request URI = %s", got)
	}
}

func TestMissingAPIKey(t *testing.T) {
	api := newFakeAPI(t)
	_, err := NewClient("", WithBaseURL(api.URL)).Emails.Get(context.Background(), "msg_1")
	if !errors.Is(err, ErrMissingAPIKey) {
		t.Errorf("err = %v, want ErrMissingAPIKey", err)
	}
	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.calls) != 0 {
		t.Error("a request was sent without an API key")
	}
}

func TestWithHTTPClient(t *testing.T) {
	api := newFakeAPI(t)
	used := false
	h := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		used = true
		return http.DefaultTransport.RoundTrip(r)
	})}
	if _, err := api.client(WithHTTPClient(h)).Domains.List(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if !used {
		t.Error("the given http.Client was not used")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRoutes(t *testing.T) {
	ctx := context.Background()
	routes := []struct {
		name     string
		invoke   func(*Client) (any, error)
		method   string
		uri      string
		body     string // the JSON request body, or "" for none
		response string // the JSON response; the result must encode back to it
	}{
		{"Emails.SendBatch", func(c *Client) (any, error) {
			return c.Emails.SendBatch(ctx, &SendBatchParams{From: "a@acme.com", TemplateID: "tmpl_1", Stream: "receipts", Batch: []BatchEmail{{To: "b@example.com", Variables: map[string]string{"n": "1"}}, {To: "c@example.com"}}})
		}, "POST", "/v1/emails/batch", `{"from":"a@acme.com","template_id":"tmpl_1","stream":"receipts","batch":[{"to":"b@example.com","variables":{"n":"1"}},{"to":"c@example.com"}]}`, batchJSON},
		{"Emails.SendBatch scheduled", func(c *Client) (any, error) {
			at := time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC)
			return c.Emails.SendBatch(ctx, &SendBatchParams{From: "a@acme.com", Subject: "s", Text: "t", Batch: []BatchEmail{{To: "b@example.com", ScheduledAt: &at}}})
		}, "POST", "/v1/emails/batch", `{"from":"a@acme.com","subject":"s","text":"t","batch":[{"to":"b@example.com","scheduled_at":"2026-11-02T09:00:00Z"}]}`, batchJSON},
		{"Emails.SendBatchEmails", func(c *Client) (any, error) {
			at := time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC)
			return c.Emails.SendBatchEmails(ctx, []SendEmailParams{
				{From: "a@acme.com", To: []string{"b@example.com"}, Cc: []string{"c@example.com"}, Subject: "s", HTML: "<p>h</p>", Tags: []Tag{{Name: "kind", Value: "receipt"}}, IdempotencyKey: "ignored"},
				{From: "news@acme.com", To: []string{"d@example.com"}, TemplateID: "tmpl_1", Variables: map[string]string{"name": "Dee"}, ScheduledAt: &at},
			})
		}, "POST", "/v1/emails/batch", `[{"from":"a@acme.com","to":["b@example.com"],"cc":["c@example.com"],"subject":"s","html":"<p>h</p>","tags":[{"name":"kind","value":"receipt"}]},{"from":"news@acme.com","to":["d@example.com"],"template_id":"tmpl_1","variables":{"name":"Dee"},"scheduled_at":"2026-11-02T09:00:00Z"}]`, batchJSON},
		{"Emails.SendBatch template", func(c *Client) (any, error) {
			return c.Emails.SendBatch(ctx, &SendBatchParams{From: "a@acme.com", ReplyTo: "r@acme.com, s@acme.com", Template: &TemplateRef{ID: "tmpl_1"}, Batch: []BatchEmail{{To: "b@example.com", Variables: map[string]string{"name": "Bo"}}}})
		}, "POST", "/v1/emails/batch", `{"from":"a@acme.com","reply_to":"r@acme.com, s@acme.com","template":{"id":"tmpl_1"},"batch":[{"to":"b@example.com","variables":{"name":"Bo"}}]}`, batchJSON},
		{"Emails.SendBatchEmails template", func(c *Client) (any, error) {
			return c.Emails.SendBatchEmails(ctx, []SendEmailParams{{From: "a@acme.com", To: []string{"b@example.com"}, ReplyTo: "r@acme.com, Ops <ops@acme.com>", Template: &TemplateRef{ID: "tmpl_1", Variables: map[string]string{"name": "Bo", "total": "9"}}}})
		}, "POST", "/v1/emails/batch", `[{"from":"a@acme.com","to":["b@example.com"],"reply_to":"r@acme.com, Ops \u003cops@acme.com\u003e","template":{"id":"tmpl_1","variables":{"name":"Bo","total":"9"}}}]`, batchJSON},
		{"Emails.Get", func(c *Client) (any, error) { return c.Emails.Get(ctx, "msg_1") }, "GET", "/v1/emails/msg_1", "", emailJSON},
		{"Emails.List", func(c *Client) (any, error) { return c.Emails.List(ctx, nil) }, "GET", "/v1/emails", "", listJSON(emailJSON)},
		{"Emails.Update", func(c *Client) (any, error) {
			return c.Emails.Update(ctx, "msg_1", &UpdateEmailParams{ScheduledAt: time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC)})
		}, "PATCH", "/v1/emails/msg_1", `{"scheduled_at":"2026-11-02T09:00:00Z"}`, emailJSON},
		{"Emails.Resend", func(c *Client) (any, error) { return c.Emails.Resend(ctx, "msg_1", nil) }, "POST", "/v1/emails/msg_1/resend", `{}`, `{"id":"msg_2","status":"queued","from":"hi@acme.com","to":["jane@example.com"],"environment":"live","credits_used":1,"scheduled_at":null,"created_at":"2026-12-25T09:00:00Z"}`},
		{"Emails.Resend to someone else", func(c *Client) (any, error) {
			return c.Emails.Resend(ctx, "msg_1", &ResendEmailParams{To: []string{"jane@example.com"}})
		}, "POST", "/v1/emails/msg_1/resend", `{"to":["jane@example.com"]}`, `{"id":"msg_2","status":"queued","from":"hi@acme.com","to":["jane@example.com"],"environment":"live","credits_used":1,"scheduled_at":null,"created_at":"2026-12-25T09:00:00Z"}`},
		{"Emails.Cancel", func(c *Client) (any, error) { return c.Emails.Cancel(ctx, "msg_1") }, "POST", "/v1/emails/msg_1/cancel", "", emailJSON},

		{"Domains.Create", func(c *Client) (any, error) {
			return c.Domains.Create(ctx, &CreateDomainParams{DomainName: "acme.com"})
		}, "POST", "/v1/domains", `{"domain_name":"acme.com"}`, domainJSON},
		{"Domains.Create return path", func(c *Client) (any, error) {
			return c.Domains.Create(ctx, &CreateDomainParams{DomainName: "acme.com", CustomReturnPath: "send"})
		}, "POST", "/v1/domains", `{"domain_name":"acme.com","custom_return_path":"send"}`, domainJSON},
		{"Domains.List", func(c *Client) (any, error) { return c.Domains.List(ctx, nil) }, "GET", "/v1/domains", "", listJSON(domainJSON)},
		{"Domains.Get", func(c *Client) (any, error) { return c.Domains.Get(ctx, "dom_1") }, "GET", "/v1/domains/dom_1", "", domainJSON},
		{"Domains.Verify", func(c *Client) (any, error) { return c.Domains.Verify(ctx, "dom_1") }, "POST", "/v1/domains/dom_1/verify", "", verificationJSON},
		{"Domains.Update tracking", func(c *Client) (any, error) {
			return c.Domains.Update(ctx, "dom_1", &UpdateDomainParams{OpenTrackingEnabled: Bool(false)})
		}, "PATCH", "/v1/domains/dom_1", `{"open_tracking_enabled":false}`, domainJSON},
		{"Domains.Update inbound on", func(c *Client) (any, error) {
			return c.Domains.Update(ctx, "dom_1", &UpdateDomainParams{InboundDomain: String("reply.acme.com")})
		}, "PATCH", "/v1/domains/dom_1", `{"inbound_domain":"reply.acme.com"}`, domainJSON},
		{"Domains.Update inbound off", func(c *Client) (any, error) {
			return c.Domains.Update(ctx, "dom_1", &UpdateDomainParams{InboundDomain: String("")})
		}, "PATCH", "/v1/domains/dom_1", `{"inbound_domain":""}`, domainJSON},
		{"Domains.Delete", func(c *Client) (any, error) { return nil, c.Domains.Delete(ctx, "dom_1") }, "DELETE", "/v1/domains/dom_1", "", deletedJSON},

		{"Templates.Create", func(c *Client) (any, error) {
			return c.Templates.Create(ctx, &CreateTemplateParams{Name: "Welcome", SubjectTemplate: "Hi {{ name }}"})
		}, "POST", "/v1/templates", `{"name":"Welcome","subject_template":"Hi {{ name }}"}`, templateJSON},
		{"Templates.Create design", func(c *Client) (any, error) {
			return c.Templates.Create(ctx, &CreateTemplateParams{Name: "Welcome", HTMLTemplate: "<p/>", Design: json.RawMessage(`{"version":1,"blocks":[]}`)})
		}, "POST", "/v1/templates", `{"name":"Welcome","html_template":"<p/>","design":{"version":1,"blocks":[]}}`, templateJSON},
		{"Emails.Validate", func(c *Client) (any, error) {
			return c.Emails.Validate(ctx, "bob@acme.com")
		}, "POST", "/v1/emails/validate", `{"email":"bob@acme.com"}`,
			`{"email":"bob@acme.com","result":"risky","reason":"disposable","checks":{"syntax":"high","dns":"high","mailbox":"high","disposable":"high","role":"low","random":"low"},"credits_used":40}`},
		{"Emails.ValidateBatch", func(c *Client) (any, error) {
			return c.Emails.ValidateBatch(ctx, []string{"bob@acme.com"})
		}, "POST", "/v1/emails/validate/batch", `{"emails":["bob@acme.com"]}`,
			`{"data":[{"email":"bob@acme.com","result":"unknown","reason":"unavailable","checks":null,"credits_used":0}],"credits_used":0}`},
		{"Emails.Share", func(c *Client) (any, error) { return c.Emails.Share(ctx, "msg_1") }, "POST", "/v1/emails/msg_1/share", "",
			`{"url":"https://api.postilon.com/t/s/msg_1?expires=1798200000&signature=x","expires_at":"2026-12-25T10:00:00Z"}`},
		{"Emails.List by date", func(c *Client) (any, error) {
			return c.Emails.List(ctx, &ListEmailsParams{From: "2026-12-01", To: "2026-12-10", TZ: "Asia/Jakarta"})
		}, "GET", "/v1/emails?from=2026-12-01&to=2026-12-10&tz=Asia%2FJakarta", "", listJSON("")},
		{"Domains.DMARCReport", func(c *Client) (any, error) {
			return c.Domains.DMARCReport(ctx, "dom_1", &DMARCReportParams{Days: 7})
		}, "GET", "/v1/domains/dom_1/dmarc?days=7", "",
			`{"host":"_dmarc.acme.com","record":"v=DMARC1; p=none","policy":"none","reporting":true,"suggested_record":"v=DMARC1; p=none","days":7,"reports":1,"reporters":["google.com"],"first_report_at":"2026-12-01T00:00:00Z","last_report_at":"2026-12-02T00:00:00Z","messages":10,"passed":9,"sources":[{"name":"Postilon","postilon":true,"ips":1,"messages":10,"passed":9,"dkim":9,"spf":9,"quarantined":1,"rejected":0}]}`},
		{"Emails.Check", func(c *Client) (any, error) {
			return c.Emails.Check(ctx, &CheckEmailParams{Subject: "Hi", HTML: "<p/>"})
		}, "POST", "/v1/emails/check", `{"subject":"Hi","html":"<p/>"}`,
			`{"passed":false,"issues":[{"code":"broken_link","severity":"error","message":"m"}],"links":[{"url":"https://a.co","type":"link","status":"broken","status_code":404}],"spam":{"score":0.5,"threshold":5,"rules":[{"name":"SUBJ_ALL_CAPS","score":0.5,"description":"d"}]}}`},
		{"Templates.List", func(c *Client) (any, error) { return c.Templates.List(ctx, &ListParams{Limit: 5}) }, "GET", "/v1/templates?limit=5", "", listJSON(templateJSON)},
		{"Templates.Get", func(c *Client) (any, error) { return c.Templates.Get(ctx, "tmpl_1") }, "GET", "/v1/templates/tmpl_1", "", templateJSON},
		{"Templates.Update", func(c *Client) (any, error) {
			return c.Templates.Update(ctx, "tmpl_1", &UpdateTemplateParams{HTMLTemplate: "<p/>"})
		}, "PATCH", "/v1/templates/tmpl_1", `{"html_template":"<p/>"}`, templateJSON},
		{"Templates.Update variables", func(c *Client) (any, error) {
			return c.Templates.Update(ctx, "tmpl_1", &UpdateTemplateParams{Variables: []TemplateVariable{{Key: "name"}, {Key: "total", Type: "number", FallbackValue: 0}}})
		}, "PATCH", "/v1/templates/tmpl_1", `{"variables":[{"key":"name","fallback_value":null},{"key":"total","type":"number","fallback_value":0}]}`, templateJSON},
		{"Templates.Update design null", func(c *Client) (any, error) {
			return c.Templates.Update(ctx, "tmpl_1", &UpdateTemplateParams{Design: json.RawMessage("null")})
		}, "PATCH", "/v1/templates/tmpl_1", `{"design":null}`, templateJSON},
		{"Templates.Publish", func(c *Client) (any, error) { return c.Templates.Publish(ctx, "tmpl_1") }, "POST", "/v1/templates/tmpl_1/publish", "", templateJSON},
		{"Templates.Update translations", func(c *Client) (any, error) {
			return c.Templates.Update(ctx, "tmpl_1", &UpdateTemplateParams{Translations: &[]TemplateTranslation{{Language: "id", SubjectTemplate: "Halo"}}})
		}, "PATCH", "/v1/templates/tmpl_1", `{"translations":[{"language":"id","subject_template":"Halo"}]}`, templateJSON},
		{"Templates.Update no translations", func(c *Client) (any, error) {
			return c.Templates.Update(ctx, "tmpl_1", &UpdateTemplateParams{Translations: &[]TemplateTranslation{}})
		}, "PATCH", "/v1/templates/tmpl_1", `{"translations":[]}`, templateJSON},
		{"Templates.Create layout", func(c *Client) (any, error) {
			return c.Templates.Create(ctx, &CreateTemplateParams{Name: "Brand", Type: "layout", HTMLTemplate: "{{ @content }}"})
		}, "POST", "/v1/templates", `{"name":"Brand","type":"layout","html_template":"{{ @content }}"}`, templateJSON},
		{"Templates.Update layout", func(c *Client) (any, error) {
			none := ""
			return c.Templates.Update(ctx, "tmpl_1", &UpdateTemplateParams{LayoutID: &none})
		}, "PATCH", "/v1/templates/tmpl_1", `{"layout_id":""}`, templateJSON},
		{"Templates.Create alias", func(c *Client) (any, error) {
			return c.Templates.Create(ctx, &CreateTemplateParams{Name: "Reset", Alias: "reset-password"})
		}, "POST", "/v1/templates", `{"name":"Reset","alias":"reset-password"}`, templateJSON},
		{"Templates.Get by alias", func(c *Client) (any, error) { return c.Templates.Get(ctx, "reset-password") }, "GET", "/v1/templates/reset-password", "", templateJSON},
		{"Templates.Update alias off", func(c *Client) (any, error) {
			return c.Templates.Update(ctx, "reset-password", &UpdateTemplateParams{Alias: String("")})
		}, "PATCH", "/v1/templates/reset-password", `{"alias":""}`, templateJSON},
		{"Templates.Duplicate", func(c *Client) (any, error) { return c.Templates.Duplicate(ctx, "tmpl_1") }, "POST", "/v1/templates/tmpl_1/duplicate", "", templateJSON},
		{"Templates.ListVersions", func(c *Client) (any, error) { return c.Templates.ListVersions(ctx, "tmpl_1", &ListParams{Limit: 5}) }, "GET", "/v1/templates/tmpl_1/versions?limit=5", "", listJSON(`{"template_id":"tmpl_1","version":2,"subject_template":"Hi","published_at":"2026-12-22T09:00:00Z"}`)},
		{"Templates.GetVersion", func(c *Client) (any, error) { return c.Templates.GetVersion(ctx, "tmpl_1", 2) }, "GET", "/v1/templates/tmpl_1/versions/2", "", `{"template_id":"tmpl_1","version":2,"subject_template":"Hi","published_at":"2026-12-22T09:00:00Z"}`},
		{"Templates.RestoreVersion", func(c *Client) (any, error) { return c.Templates.RestoreVersion(ctx, "tmpl_1", 2) }, "POST", "/v1/templates/tmpl_1/versions/2/restore", "", templateJSON},
		{"Templates.CreateEditorSession", func(c *Client) (any, error) {
			return c.Templates.CreateEditorSession(ctx, "tmpl_1", &CreateEditorSessionParams{Origins: []string{"https://a.com"}, Customer: "shop_1"})
		}, "POST", "/v1/templates/tmpl_1/editor-sessions", `{"origins":["https://a.com"],"customer":"shop_1"}`, `{"id":"eds_1","template_id":"tmpl_1","origins":["https://a.com"],"customer":"shop_1","can_publish":false,"expires_at":"2026-12-24T10:00:00Z","created_at":"2026-12-24T09:00:00Z","url":"https://embed.postilon.com/editor/eds_1#pse_1"}`},
		{"Templates.DeleteEditorSession", func(c *Client) (any, error) { return nil, c.Templates.DeleteEditorSession(ctx, "tmpl_1", "eds_1") }, "DELETE", "/v1/templates/tmpl_1/editor-sessions/eds_1", "", deletedJSON},
		{"Templates.Delete", func(c *Client) (any, error) { return nil, c.Templates.Delete(ctx, "tmpl_1") }, "DELETE", "/v1/templates/tmpl_1", "", deletedJSON},

		{"Files.Upload", func(c *Client) (any, error) {
			return c.Files.Upload(ctx, &UploadFileParams{Filename: "a.pdf", ContentType: "application/pdf", Content: []byte("%PDF-")})
		}, "POST", "/v1/files", `{"filename":"a.pdf","content_type":"application/pdf","content":"JVBERi0="}`, fileJSON},
		{"Files.List", func(c *Client) (any, error) { return c.Files.List(ctx, nil) }, "GET", "/v1/files", "", listJSON(fileJSON)},
		{"Files.Delete", func(c *Client) (any, error) { return nil, c.Files.Delete(ctx, "file_1") }, "DELETE", "/v1/files/file_1", "", deletedJSON},

		{"Suppressions.List", func(c *Client) (any, error) { return c.Suppressions.List(ctx, &ListParams{Offset: 100}) }, "GET", "/v1/suppressions?offset=100", "", listJSON(suppressionJSON)},
		{"Suppressions.Create", func(c *Client) (any, error) {
			return c.Suppressions.Create(ctx, &CreateSuppressionParams{EmailAddress: "jane@example.com"})
		}, "POST", "/v1/suppressions", `{"email_address":"jane@example.com"}`, suppressionJSON},
		{"Suppressions.Create in a stream", func(c *Client) (any, error) {
			return c.Suppressions.Create(ctx, &CreateSuppressionParams{EmailAddress: "jane@example.com", Reason: "unsubscribe", Stream: "marketing"})
		}, "POST", "/v1/suppressions", `{"email_address":"jane@example.com","reason":"unsubscribe","stream":"marketing"}`, suppressionJSON},
		{"Suppressions.Search", func(c *Client) (any, error) {
			return c.Suppressions.Search(ctx, "@acme.com", &ListParams{Limit: 10})
		}, "GET", "/v1/suppressions?limit=10&q=%40acme.com", "", listJSON(suppressionJSON)},
		{"Suppressions.Search from the start", func(c *Client) (any, error) { return c.Suppressions.Search(ctx, "jane", nil) }, "GET", "/v1/suppressions?q=jane", "", listJSON(suppressionJSON)},
		{"Suppressions.Delete", func(c *Client) (any, error) { return nil, c.Suppressions.Delete(ctx, "sup_1") }, "DELETE", "/v1/suppressions/sup_1", "", deletedJSON},

		{"Streams.List", func(c *Client) (any, error) { return c.Streams.List(ctx) }, "GET", "/v1/streams", "", streamsJSON},
		{"Streams.Create", func(c *Client) (any, error) {
			return c.Streams.Create(ctx, &CreateStreamParams{Name: "receipts", Description: "Order receipts"})
		}, "POST", "/v1/streams", `{"name":"receipts","description":"Order receipts"}`, streamJSON},
		{"Streams.Create without description", func(c *Client) (any, error) {
			return c.Streams.Create(ctx, &CreateStreamParams{Name: "receipts"})
		}, "POST", "/v1/streams", `{"name":"receipts"}`, streamJSON},
		{"Streams.Get", func(c *Client) (any, error) { return c.Streams.Get(ctx, "receipts") }, "GET", "/v1/streams/receipts", "", streamJSON},
		{"Streams.Update", func(c *Client) (any, error) {
			return c.Streams.Update(ctx, "receipts", &UpdateStreamParams{Description: "Order receipts"})
		}, "PATCH", "/v1/streams/receipts", `{"description":"Order receipts"}`, streamJSON},
		{"Streams.Update clearing the description", func(c *Client) (any, error) {
			return c.Streams.Update(ctx, "receipts", &UpdateStreamParams{})
		}, "PATCH", "/v1/streams/receipts", `{"description":""}`, streamJSON},
		{"Streams.Delete", func(c *Client) (any, error) { return nil, c.Streams.Delete(ctx, "receipts") }, "DELETE", "/v1/streams/receipts", "", deletedJSON},

		{"Webhooks.Create", func(c *Client) (any, error) {
			return c.Webhooks.Create(ctx, &CreateWebhookParams{URL: "https://acme.com/hook", SubscribedEvents: []string{"email.bounced"}})
		}, "POST", "/v1/webhooks", `{"url":"https://acme.com/hook","subscribed_events":["email.bounced"]}`, webhookJSON},
		{"Webhooks.List", func(c *Client) (any, error) { return c.Webhooks.List(ctx, nil) }, "GET", "/v1/webhooks", "", listJSON(webhookJSON)},
		{"Webhooks.Get", func(c *Client) (any, error) { return c.Webhooks.Get(ctx, "wh_1") }, "GET", "/v1/webhooks/wh_1", "", webhookJSON},
		{"Webhooks.Update", func(c *Client) (any, error) {
			return c.Webhooks.Update(ctx, "wh_1", &UpdateWebhookParams{IsActive: Bool(false), Description: String(""), Batch: Bool(true)})
		}, "PATCH", "/v1/webhooks/wh_1", `{"is_active":false,"description":"","batch":true}`, webhookJSON},
		{"Webhooks.Delete", func(c *Client) (any, error) { return nil, c.Webhooks.Delete(ctx, "wh_1") }, "DELETE", "/v1/webhooks/wh_1", "", deletedJSON},
		{"Webhooks.Test", func(c *Client) (any, error) { return c.Webhooks.Test(ctx, "wh_1") }, "POST", "/v1/webhooks/wh_1/test", "", deliveryJSON},
		{"Webhooks.ListEventTypes", func(c *Client) (any, error) {
			types, err := c.Webhooks.ListEventTypes(ctx)
			return map[string][]string{"data": types}, err
		}, "GET", "/v1/webhooks/events", "", eventTypesJSON},
		{"Webhooks.ListDeliveries", func(c *Client) (any, error) {
			return c.Webhooks.ListDeliveries(ctx, &ListWebhookDeliveriesParams{WebhookID: "wh_1"})
		}, "GET", "/v1/webhooks/deliveries?webhook_id=wh_1", "", listJSON(deliveryJSON)},
		{"Webhooks.ListDeliveries by status", func(c *Client) (any, error) {
			return c.Webhooks.ListDeliveries(ctx, &ListWebhookDeliveriesParams{WebhookID: "wh_1", Status: "failed"})
		}, "GET", "/v1/webhooks/deliveries?status=failed&webhook_id=wh_1", "", listJSON(deliveryJSON)},
		{"Webhooks.ReplayFailed", func(c *Client) (any, error) {
			queued, err := c.Webhooks.ReplayFailed(ctx, "wh_1")
			return map[string]int{"queued": queued}, err
		}, "POST", "/v1/webhooks/wh_1/replay-failed", "", `{"queued":3}`},
		{"Webhooks.RotateSecret", func(c *Client) (any, error) { return c.Webhooks.RotateSecret(ctx, "wh_1", nil) }, "POST", "/v1/webhooks/wh_1/rotate-secret", `{}`, webhookJSON},
		{"Webhooks.RotateSecret at once", func(c *Client) (any, error) {
			return c.Webhooks.RotateSecret(ctx, "wh_1", &RotateWebhookSecretParams{KeepOldHours: Int(0)})
		}, "POST", "/v1/webhooks/wh_1/rotate-secret", `{"keep_old_hours":0}`, webhookJSON},
		{"Webhooks.ReplayDelivery", func(c *Client) (any, error) { return c.Webhooks.ReplayDelivery(ctx, "whd_1") }, "POST", "/v1/webhooks/deliveries/whd_1/replay", "", deliveryJSON},

		{"Inbound.List", func(c *Client) (any, error) { return c.Inbound.List(ctx, &ListInboundParams{Q: "order", Limit: 10}) }, "GET", "/v1/inbound?limit=10&q=order", "", listJSON(inboundJSON)},
		{"Inbound.Forward", func(c *Client) (any, error) {
			return c.Inbound.Forward(ctx, "inb_1", &ForwardInboundParams{To: []string{"jane@example.com"}, From: "desk@acme.com"})
		}, "POST", "/v1/inbound/inb_1/forward", `{"to":["jane@example.com"],"from":"desk@acme.com"}`, `{"id":"msg_1","status":"queued","from":"desk@acme.com","to":["jane@example.com"],"environment":"live","credits_used":1,"scheduled_at":null,"created_at":"2026-12-22T09:00:00Z"}`},
		{"ForwardingRules.Create", func(c *Client) (any, error) {
			return c.ForwardingRules.Create(ctx, &CreateForwardingRuleParams{Recipient: "support@reply.acme.com", FromContains: "@stripe.com", ForwardTo: []string{"team@acme.com"}})
		}, "POST", "/v1/forwarding-rules", `{"recipient":"support@reply.acme.com","from_contains":"@stripe.com","forward_to":["team@acme.com"]}`, forwardingRuleJSON},
		{"ForwardingRules.List", func(c *Client) (any, error) { return c.ForwardingRules.List(ctx) }, "GET", "/v1/forwarding-rules", "", listJSON(forwardingRuleJSON)},
		{"ForwardingRules.Get", func(c *Client) (any, error) { return c.ForwardingRules.Get(ctx, "fwd_1") }, "GET", "/v1/forwarding-rules/fwd_1", "", forwardingRuleJSON},
		{"ForwardingRules.Update", func(c *Client) (any, error) {
			return c.ForwardingRules.Update(ctx, "fwd_1", &UpdateForwardingRuleParams{Enabled: Bool(false)})
		}, "PATCH", "/v1/forwarding-rules/fwd_1", `{"enabled":false}`, forwardingRuleJSON},
		{"ForwardingRules.Delete", func(c *Client) (any, error) { return nil, c.ForwardingRules.Delete(ctx, "fwd_1") }, "DELETE", "/v1/forwarding-rules/fwd_1", "", deletedJSON},
		{"Inbound.Get", func(c *Client) (any, error) { return c.Inbound.Get(ctx, "inb_1") }, "GET", "/v1/inbound/inb_1", "", inboundJSON},

		{"Domains.ConnectLink", func(c *Client) (any, error) { return c.Domains.ConnectLink(ctx, "dom_1") }, "GET", "/v1/domains/dom_1/connect-link", "", `{"object":"connect_link","supported":true,"dns_provider":"cloudflare","links":[{"purpose":"mail","url":"https://dash.cloudflare.com/domainconnect/v2/x"}]}`},
		{"Domains.GetTracking", func(c *Client) (any, error) { return c.Domains.GetTracking(ctx, "dom_1") }, "GET", "/v1/domains/dom_1/tracking", "", trackingJSON},
		{"Domains.SetTracking", func(c *Client) (any, error) {
			return c.Domains.SetTracking(ctx, "dom_1", &SetTrackingDomainParams{Subdomain: "links"})
		}, "PUT", "/v1/domains/dom_1/tracking", `{"subdomain":"links"}`, trackingJSON},
		{"Domains.VerifyTracking", func(c *Client) (any, error) { return c.Domains.VerifyTracking(ctx, "dom_1") }, "POST", "/v1/domains/dom_1/tracking/verify", "", trackingJSON},
		{"Domains.DeleteTracking", func(c *Client) (any, error) { return nil, c.Domains.DeleteTracking(ctx, "dom_1") }, "DELETE", "/v1/domains/dom_1/tracking", "", deletedJSON},

		{"Inboxes.Create", func(c *Client) (any, error) {
			return c.Inboxes.Create(ctx, &CreateInboxParams{EmailAddress: "support@reply.acme.com", Name: "Support", FromName: "Acme Support"})
		}, "POST", "/v1/inboxes", `{"email_address":"support@reply.acme.com","name":"Support","from_name":"Acme Support"}`, inboxJSON},
		{"Inboxes.List", func(c *Client) (any, error) { return c.Inboxes.List(ctx) }, "GET", "/v1/inboxes", "", listJSON(inboxJSON)},
		{"Inboxes.Get by address", func(c *Client) (any, error) { return c.Inboxes.Get(ctx, "support@reply.acme.com") }, "GET", "/v1/inboxes/support@reply.acme.com", "", inboxJSON},
		{"Inboxes.Update", func(c *Client) (any, error) {
			return c.Inboxes.Update(ctx, "ibx_1", &UpdateInboxParams{FromName: String("")})
		}, "PATCH", "/v1/inboxes/ibx_1", `{"from_name":""}`, inboxJSON},
		{"Inboxes.Delete", func(c *Client) (any, error) { return nil, c.Inboxes.Delete(ctx, "ibx_1") }, "DELETE", "/v1/inboxes/ibx_1", "", `{"object":"inbox","id":"ibx_1","deleted":true}`},
		{"Inboxes.SendEmail", func(c *Client) (any, error) {
			return c.Inboxes.SendEmail(ctx, "ibx_1", &SendInboxEmailParams{To: []string{"jane@example.com"}, Subject: "Hello", Text: "Hi", Attachments: []Attachment{{FileID: "file_1"}}})
		}, "POST", "/v1/inboxes/ibx_1/emails", `{"to":["jane@example.com"],"subject":"Hello","text":"Hi","attachments":[{"file_id":"file_1"}]}`, inboxEmailJSON},
		{"Inboxes.ListThreads", func(c *Client) (any, error) { return c.Inboxes.ListThreads(ctx, "ibx_1", nil) }, "GET", "/v1/inboxes/ibx_1/threads", "", listJSON(threadJSON)},
		{"Inboxes.ListThreads filtered", func(c *Client) (any, error) {
			return c.Inboxes.ListThreads(ctx, "ibx_1", &ListThreadsParams{Folders: []string{"inbox", "archive"}, Labels: []string{"lbl_1", "lbl_2"}, Read: Bool(false), Q: "refund", Limit: 20})
		}, "GET", "/v1/inboxes/ibx_1/threads?folders=inbox%2Carchive&labels=lbl_1%2Clbl_2&limit=20&q=refund&read=false", "", listJSON(threadJSON)},
		{"Inboxes.SearchThreads", func(c *Client) (any, error) {
			return c.Inboxes.SearchThreads(ctx, "ibx_1", "refund", &ListThreadsParams{Folders: []string{"spam"}})
		}, "GET", "/v1/inboxes/ibx_1/threads/search?folders=spam&query=refund", "", listJSON(threadJSON)},
		{"Inboxes.GetThread", func(c *Client) (any, error) { return c.Inboxes.GetThread(ctx, "ibx_1", "thr_1") }, "GET", "/v1/inboxes/ibx_1/threads/thr_1", "", threadJSON},
		{"Inboxes.UpdateThread", func(c *Client) (any, error) {
			return c.Inboxes.UpdateThread(ctx, "ibx_1", "thr_1", &UpdateThreadParams{Read: Bool(true), Folder: "archive"})
		}, "PATCH", "/v1/inboxes/ibx_1/threads/thr_1", `{"read":true,"folder":"archive"}`, threadJSON},
		{"Inboxes.DeleteThread", func(c *Client) (any, error) { return nil, c.Inboxes.DeleteThread(ctx, "ibx_1", "thr_1") }, "DELETE", "/v1/inboxes/ibx_1/threads/thr_1", "", `{"object":"inbox_thread","id":"thr_1","deleted":true}`},
		{"Inboxes.ListThreadEmails", func(c *Client) (any, error) { return c.Inboxes.ListThreadEmails(ctx, "ibx_1", "thr_1") }, "GET", "/v1/inboxes/ibx_1/threads/thr_1/emails", "", listJSON(inboxMessageJSON)},
		{"Inboxes.GetThreadEmail", func(c *Client) (any, error) { return c.Inboxes.GetThreadEmail(ctx, "ibx_1", "thr_1", "inb_1") }, "GET", "/v1/inboxes/ibx_1/threads/thr_1/emails/inb_1", "", inboxMessageJSON},
		{"Inboxes.Reply", func(c *Client) (any, error) {
			return c.Inboxes.Reply(ctx, "ibx_1", "thr_1", "inb_1", &ReplyParams{Text: "On it.", ReplyAll: true, Bcc: []string{"audit@acme.com"}})
		}, "POST", "/v1/inboxes/ibx_1/threads/thr_1/emails/inb_1/reply", `{"text":"On it.","reply_all":true,"bcc":["audit@acme.com"]}`, inboxEmailJSON},
		{"Inboxes.UpdateThread unassigning", func(c *Client) (any, error) {
			return c.Inboxes.UpdateThread(ctx, "ibx_1", "thr_1", &UpdateThreadParams{AssigneeEmail: String("")})
		}, "PATCH", "/v1/inboxes/ibx_1/threads/thr_1", `{"assignee_email":""}`, threadJSON},
		{"Inboxes.ListThreads unassigned", func(c *Client) (any, error) {
			return c.Inboxes.ListThreads(ctx, "ibx_1", &ListThreadsParams{Assignee: "none"})
		}, "GET", "/v1/inboxes/ibx_1/threads?assignee=none", "", listJSON(threadJSON)},
		{"Inboxes.Forward", func(c *Client) (any, error) {
			return c.Inboxes.Forward(ctx, "ibx_1", "thr_1", "inb_1", &ForwardParams{To: []string{"finance@acme.com"}, Text: "FYI"})
		}, "POST", "/v1/inboxes/ibx_1/threads/thr_1/emails/inb_1/forward", `{"to":["finance@acme.com"],"text":"FYI"}`, inboxEmailJSON},
		{"Inboxes.CreateDraft", func(c *Client) (any, error) {
			return c.Inboxes.CreateDraft(ctx, "ibx_1", &CreateDraftParams{ThreadID: "thr_1", ReplyToEmailID: "inb_1", Text: "On it."})
		}, "POST", "/v1/inboxes/ibx_1/drafts", `{"thread_id":"thr_1","reply_to_email_id":"inb_1","text":"On it."}`, draftJSON},
		{"Inboxes.ListDrafts", func(c *Client) (any, error) {
			return c.Inboxes.ListDrafts(ctx, "ibx_1", &ListDraftsParams{ThreadID: "thr_1", Limit: 10})
		}, "GET", "/v1/inboxes/ibx_1/drafts?limit=10&thread_id=thr_1", "", listJSON(draftJSON)},
		{"Inboxes.GetDraft", func(c *Client) (any, error) { return c.Inboxes.GetDraft(ctx, "ibx_1", "drf_1") }, "GET", "/v1/inboxes/ibx_1/drafts/drf_1", "", draftJSON},
		{"Inboxes.UpdateDraft", func(c *Client) (any, error) {
			return c.Inboxes.UpdateDraft(ctx, "ibx_1", "drf_1", &UpdateDraftParams{Cc: &[]string{}, Subject: String("")})
		}, "PATCH", "/v1/inboxes/ibx_1/drafts/drf_1", `{"cc":[],"subject":""}`, draftJSON},
		{"Inboxes.DeleteDraft", func(c *Client) (any, error) { return nil, c.Inboxes.DeleteDraft(ctx, "ibx_1", "drf_1") }, "DELETE", "/v1/inboxes/ibx_1/drafts/drf_1", "", `{"object":"inbox_draft","id":"drf_1","deleted":true}`},
		{"Inboxes.SendDraftIfUnchanged", func(c *Client) (any, error) {
			return c.Inboxes.SendDraftIfUnchanged(ctx, "ibx_1", "drf_1", time.Date(2026, 12, 23, 8, 0, 0, 0, time.UTC))
		}, "POST", "/v1/inboxes/ibx_1/drafts/drf_1/send", `{"expected_updated_at":"2026-12-23T08:00:00Z"}`, inboxEmailJSON},
		{"Inboxes.AddDraftAttachment", func(c *Client) (any, error) {
			return c.Inboxes.AddDraftAttachment(ctx, "ibx_1", "drf_1", &AddDraftAttachmentParams{Filename: "a.txt", Content: []byte("hi")})
		}, "POST", "/v1/inboxes/ibx_1/drafts/drf_1/attachments", `{"filename":"a.txt","content":"aGk="}`, draftJSON},
		{"Inboxes.DeleteDraftAttachment", func(c *Client) (any, error) { return c.Inboxes.DeleteDraftAttachment(ctx, "ibx_1", "drf_1", "att_1") }, "DELETE", "/v1/inboxes/ibx_1/drafts/drf_1/attachments/att_1", "", draftJSON},
		{"Inboxes.SendDraft", func(c *Client) (any, error) { return c.Inboxes.SendDraft(ctx, "ibx_1", "drf_1") }, "POST", "/v1/inboxes/ibx_1/drafts/drf_1/send", "", inboxEmailJSON},
		{"Inboxes.AddThreadLabels", func(c *Client) (any, error) {
			return c.Inboxes.AddThreadLabels(ctx, "ibx_1", "thr_1", []string{"lbl_1"})
		}, "POST", "/v1/inboxes/ibx_1/threads/thr_1/labels", `{"labels":["lbl_1"]}`, listJSON(labelJSON)},
		{"Inboxes.SetThreadLabels clearing", func(c *Client) (any, error) {
			return c.Inboxes.SetThreadLabels(ctx, "ibx_1", "thr_1", nil)
		}, "PUT", "/v1/inboxes/ibx_1/threads/thr_1/labels", `{"labels":[]}`, `{"object":"list","data":[],"count":0,"total":0,"has_more":false}`},
		{"Inboxes.RemoveThreadLabel", func(c *Client) (any, error) {
			return c.Inboxes.RemoveThreadLabel(ctx, "ibx_1", "thr_1", "lbl_2")
		}, "DELETE", "/v1/inboxes/ibx_1/threads/thr_1/labels/lbl_2", "", listJSON(labelJSON)},
		{"Inboxes.CreateLabel", func(c *Client) (any, error) {
			return c.Inboxes.CreateLabel(ctx, "ibx_1", &CreateLabelParams{Name: "Billing"})
		}, "POST", "/v1/inboxes/ibx_1/labels", `{"name":"Billing"}`, labelJSON},
		{"Inboxes.ListLabels", func(c *Client) (any, error) { return c.Inboxes.ListLabels(ctx, "ibx_1") }, "GET", "/v1/inboxes/ibx_1/labels", "", listJSON(labelJSON)},
		{"Inboxes.UpdateLabel", func(c *Client) (any, error) {
			return c.Inboxes.UpdateLabel(ctx, "ibx_1", "lbl_1", &UpdateLabelParams{Color: String("#1f6feb")})
		}, "PATCH", "/v1/inboxes/ibx_1/labels/lbl_1", `{"color":"#1f6feb"}`, labelJSON},
		{"Inboxes.DeleteLabel", func(c *Client) (any, error) { return nil, c.Inboxes.DeleteLabel(ctx, "ibx_1", "lbl_1") }, "DELETE", "/v1/inboxes/ibx_1/labels/lbl_1", "", `{"object":"inbox_label","id":"lbl_1","deleted":true}`},

		{"Contacts.Create", func(c *Client) (any, error) {
			return c.Contacts.Create(ctx, &CreateContactParams{Email: "jane@example.com", FirstName: "Jane", Properties: map[string]any{"plan": "pro"},
				Segments: []SegmentRef{{ID: "seg_1"}}, Topics: []TopicSubscription{{ID: "top_1", Subscription: "opt_in"}}})
		}, "POST", "/v1/contacts", `{"email":"jane@example.com","first_name":"Jane","properties":{"plan":"pro"},"segments":[{"id":"seg_1"}],"topics":[{"id":"top_1","subscription":"opt_in"}]}`, contactJSON},
		{"Contacts.List", func(c *Client) (any, error) {
			return c.Contacts.List(ctx, &ListContactsParams{Q: "jane", SegmentID: "seg_1", Limit: 10})
		}, "GET", "/v1/contacts?limit=10&q=jane&segment_id=seg_1", "", listJSON(contactJSON)},
		{"Contacts.Get by email", func(c *Client) (any, error) { return c.Contacts.Get(ctx, "jane@example.com") }, "GET", "/v1/contacts/jane@example.com", "", contactJSON},
		{"Contacts.Update", func(c *Client) (any, error) {
			return c.Contacts.Update(ctx, "con_1", &UpdateContactParams{Unsubscribed: Bool(false), LastName: String(""), Properties: map[string]any{"seats": 5, "plan": nil}})
		}, "PATCH", "/v1/contacts/con_1", `{"unsubscribed":false,"last_name":"","properties":{"seats":5,"plan":null}}`, contactJSON},
		{"Contacts.Delete", func(c *Client) (any, error) { return nil, c.Contacts.Delete(ctx, "con_1") }, "DELETE", "/v1/contacts/con_1", "", deletedJSON},
		{"Contacts.ListSegments", func(c *Client) (any, error) { return c.Contacts.ListSegments(ctx, "con_1") }, "GET", "/v1/contacts/con_1/segments", "", listJSON(segmentJSON)},
		{"Contacts.AddToSegment", func(c *Client) (any, error) { return nil, c.Contacts.AddToSegment(ctx, "jane@example.com", "seg_1") }, "POST", "/v1/contacts/jane@example.com/segments/seg_1", "", membershipJSON},
		{"Contacts.RemoveFromSegment", func(c *Client) (any, error) { return nil, c.Contacts.RemoveFromSegment(ctx, "con_1", "seg_1") }, "DELETE", "/v1/contacts/con_1/segments/seg_1", "", membershipJSON},
		{"Contacts.ListTopics", func(c *Client) (any, error) { return c.Contacts.ListTopics(ctx, "con_1") }, "GET", "/v1/contacts/con_1/topics", "", listJSON(contactTopicJSON)},
		{"Contacts.ListConsents", func(c *Client) (any, error) {
			return c.Contacts.ListConsents(ctx, "ann@example.com", &ListParams{Limit: 5})
		}, "GET", "/v1/contacts/ann@example.com/consents?limit=5", "", listJSON(contactConsentJSON)},
		{"Contacts.UpdateTopics", func(c *Client) (any, error) {
			return c.Contacts.UpdateTopics(ctx, "con_1", []TopicSubscription{{ID: "top_1", Subscription: "opt_out"}})
		}, "PATCH", "/v1/contacts/con_1/topics", `{"topics":[{"id":"top_1","subscription":"opt_out"}]}`, listJSON(contactTopicJSON)},
		{"Contacts.ListImports", func(c *Client) (any, error) { return c.Contacts.ListImports(ctx) }, "GET", "/v1/contacts/imports", "", listJSON(importJSON)},
		{"Contacts.GetImport", func(c *Client) (any, error) { return c.Contacts.GetImport(ctx, "imp_1") }, "GET", "/v1/contacts/imports/imp_1", "", importJSON},

		{"ContactProperties.Create", func(c *Client) (any, error) {
			return c.ContactProperties.Create(ctx, &CreateContactPropertyParams{Key: "plan", Type: "string", FallbackValue: "free"})
		}, "POST", "/v1/contact-properties", `{"key":"plan","type":"string","fallback_value":"free"}`, propertyJSON},
		{"ContactProperties.List", func(c *Client) (any, error) { return c.ContactProperties.List(ctx) }, "GET", "/v1/contact-properties", "", listJSON(propertyJSON)},
		{"ContactProperties.Get", func(c *Client) (any, error) { return c.ContactProperties.Get(ctx, "prop_1") }, "GET", "/v1/contact-properties/prop_1", "", propertyJSON},
		{"ContactProperties.Update removing the fallback", func(c *Client) (any, error) {
			return c.ContactProperties.Update(ctx, "prop_1", &UpdateContactPropertyParams{})
		}, "PATCH", "/v1/contact-properties/prop_1", `{"fallback_value":null}`, propertyJSON},
		{"ContactProperties.Delete", func(c *Client) (any, error) { return nil, c.ContactProperties.Delete(ctx, "prop_1") }, "DELETE", "/v1/contact-properties/prop_1", "", deletedJSON},

		{"Segments.Create", func(c *Client) (any, error) { return c.Segments.Create(ctx, &SegmentParams{Name: "Customers"}) }, "POST", "/v1/segments", `{"name":"Customers"}`, segmentJSON},
		{"Segments.Create with conditions", func(c *Client) (any, error) {
			return c.Segments.Create(ctx, &SegmentParams{Name: "Beta", Conditions: &SegmentConditions{Type: "and", Rules: []SegmentConditions{
				{Type: "rule", Field: "contact.properties.beta", Operator: "eq", Value: false}, {Type: "rule", Field: "contact.first_name", Operator: "exists"}}}})
		}, "POST", "/v1/segments", `{"name":"Beta","conditions":{"type":"and","rules":[{"type":"rule","field":"contact.properties.beta","operator":"eq","value":false},{"type":"rule","field":"contact.first_name","operator":"exists"}]}}`, segmentJSON},
		{"Segments.Preview", func(c *Client) (any, error) {
			n, err := c.Segments.Preview(ctx, &SegmentConditions{Type: "rule", Field: "contact.created_at", Operator: "within_days", Value: 30})
			return map[string]int{"contact_count": n}, err
		}, "POST", "/v1/segments/preview", `{"conditions":{"type":"rule","field":"contact.created_at","operator":"within_days","value":30}}`, `{"contact_count":3}`},
		{"Segments.List", func(c *Client) (any, error) { return c.Segments.List(ctx) }, "GET", "/v1/segments", "", listJSON(segmentJSON)},
		{"Segments.Get", func(c *Client) (any, error) { return c.Segments.Get(ctx, "seg_1") }, "GET", "/v1/segments/seg_1", "", segmentJSON},
		{"Segments.Update", func(c *Client) (any, error) { return c.Segments.Update(ctx, "seg_1", &SegmentParams{Name: "Buyers"}) }, "PATCH", "/v1/segments/seg_1", `{"name":"Buyers"}`, segmentJSON},
		{"Segments.Delete", func(c *Client) (any, error) { return nil, c.Segments.Delete(ctx, "seg_1") }, "DELETE", "/v1/segments/seg_1", "", deletedJSON},
		{"Segments.ListContacts", func(c *Client) (any, error) {
			return c.Segments.ListContacts(ctx, "seg_1", &ListParams{Offset: 100})
		}, "GET", "/v1/segments/seg_1/contacts?offset=100", "", listJSON(contactJSON)},

		{"Topics.Create", func(c *Client) (any, error) {
			return c.Topics.Create(ctx, &CreateTopicParams{Name: "Product news", DefaultSubscription: "opt_in", Visibility: "public"})
		}, "POST", "/v1/topics", `{"name":"Product news","default_subscription":"opt_in","visibility":"public"}`, topicJSON},
		{"Topics.List", func(c *Client) (any, error) { return c.Topics.List(ctx) }, "GET", "/v1/topics", "", listJSON(topicJSON)},
		{"Topics.Get", func(c *Client) (any, error) { return c.Topics.Get(ctx, "top_1") }, "GET", "/v1/topics/top_1", "", topicJSON},
		{"Topics.Update", func(c *Client) (any, error) {
			return c.Topics.Update(ctx, "top_1", &UpdateTopicParams{Description: String("")})
		}, "PATCH", "/v1/topics/top_1", `{"description":""}`, topicJSON},
		{"Forms.Create", func(c *Client) (any, error) {
			return c.Forms.Create(ctx, &FormParams{Name: "Newsletter", SegmentIDs: &[]string{"seg_1"}, Confirmation: &FormConfirmation{From: "news@acme.com"}})
		}, "POST", "/v1/forms", `{"name":"Newsletter","segment_ids":["seg_1"],"confirmation":{"from":"news@acme.com"}}`, formJSON},
		{"Forms.List", func(c *Client) (any, error) { return c.Forms.List(ctx) }, "GET", "/v1/forms", "", listJSON(formJSON)},
		{"Forms.Get", func(c *Client) (any, error) { return c.Forms.Get(ctx, "frm_1") }, "GET", "/v1/forms/frm_1", "", formJSON},
		{"Forms.Update", func(c *Client) (any, error) {
			return c.Forms.Update(ctx, "frm_1", &FormParams{DoubleOptIn: Bool(false), TopicIDs: &[]string{}})
		}, "PATCH", "/v1/forms/frm_1", `{"double_opt_in":false,"topic_ids":[]}`, formJSON},
		{"Forms.Delete", func(c *Client) (any, error) { return nil, c.Forms.Delete(ctx, "frm_1") }, "DELETE", "/v1/forms/frm_1", "", deletedJSON},
		{"Forms.ListSubmissions", func(c *Client) (any, error) {
			return c.Forms.ListSubmissions(ctx, "frm_1", &ListFormSubmissionsParams{Status: "confirmed", Limit: 5})
		}, "GET", "/v1/forms/frm_1/submissions?limit=5&status=confirmed", "", listJSON(submissionJSON)},
		{"Topics.Delete", func(c *Client) (any, error) { return nil, c.Topics.Delete(ctx, "top_1") }, "DELETE", "/v1/topics/top_1", "", deletedJSON},

		{"Marketing.Usage", func(c *Client) (any, error) { return c.Marketing.Usage(ctx) }, "GET", "/v1/marketing/usage", "", usageJSON},
		{"Marketing.GetSettings", func(c *Client) (any, error) { return c.Marketing.GetSettings(ctx) }, "GET", "/v1/marketing/settings", "", settingsJSON},
		{"Marketing.UpdateSettings", func(c *Client) (any, error) {
			return c.Marketing.UpdateSettings(ctx, &MarketingSettings{PostalAddress: "Acme Inc., Jl. Sudirman 1, Jakarta", ContactLimit: &ContactLimit{Emails: 3, Days: 7}})
		}, "PUT", "/v1/marketing/settings", settingsJSON, settingsJSON},

		{"Broadcasts.Create", func(c *Client) (any, error) {
			return c.Broadcasts.Create(ctx, &CreateBroadcastParams{Name: "December news", From: "Acme <news@acme.com>", Subject: "What is new", SegmentID: "seg_1", HTML: "<p/>"})
		}, "POST", "/v1/broadcasts", `{"name":"December news","from":"Acme <news@acme.com>","subject":"What is new","segment_id":"seg_1","html":"<p/>"}`, broadcastJSON},
		{"Broadcasts.Create and schedule", func(c *Client) (any, error) {
			at := time.Date(2026, 12, 24, 2, 0, 0, 0, time.UTC)
			return c.Broadcasts.Create(ctx, &CreateBroadcastParams{SegmentID: "seg_1", Send: true, ScheduledAt: &at})
		}, "POST", "/v1/broadcasts", `{"segment_id":"seg_1","send":true,"scheduled_at":"2026-12-24T02:00:00Z"}`, broadcastJSON},
		{"Broadcasts.List", func(c *Client) (any, error) { return c.Broadcasts.List(ctx, nil) }, "GET", "/v1/broadcasts", "", listJSON(broadcastJSON)},
		{"Broadcasts.Get", func(c *Client) (any, error) { return c.Broadcasts.Get(ctx, "bc_1") }, "GET", "/v1/broadcasts/bc_1", "", broadcastJSON},
		{"Broadcasts.Update", func(c *Client) (any, error) {
			return c.Broadcasts.Update(ctx, "bc_1", &UpdateBroadcastParams{TopicID: String(""), Design: json.RawMessage("null")})
		}, "PATCH", "/v1/broadcasts/bc_1", `{"topic_id":"","design":null}`, broadcastJSON},
		{"Broadcasts.Delete", func(c *Client) (any, error) { return nil, c.Broadcasts.Delete(ctx, "bc_1") }, "DELETE", "/v1/broadcasts/bc_1", "", deletedJSON},
		{"Broadcasts.Send now", func(c *Client) (any, error) { return c.Broadcasts.Send(ctx, "bc_1", nil) }, "POST", "/v1/broadcasts/bc_1/send", "", broadcastJSON},
		{"Broadcasts.Send scheduled", func(c *Client) (any, error) {
			at := time.Date(2026, 12, 24, 9, 0, 0, 0, time.FixedZone("WIB", 7*3600))
			return c.Broadcasts.Send(ctx, "bc_1", &SendBroadcastParams{ScheduledAt: &at})
		}, "POST", "/v1/broadcasts/bc_1/send", `{"scheduled_at":"2026-12-24T09:00:00+07:00"}`, broadcastJSON},
		{"Broadcasts.Cancel", func(c *Client) (any, error) { return c.Broadcasts.Cancel(ctx, "bc_1") }, "POST", "/v1/broadcasts/bc_1/cancel", "", cancelJSON},
		{"Broadcasts.ChooseWinner", func(c *Client) (any, error) { return c.Broadcasts.ChooseWinner(ctx, "bc_1", "b") }, "POST", "/v1/broadcasts/bc_1/winner", `{"winner":"b"}`, broadcastJSON},
		{"Broadcasts.Duplicate", func(c *Client) (any, error) { return c.Broadcasts.Duplicate(ctx, "bc_1") }, "POST", "/v1/broadcasts/bc_1/duplicate", "", broadcastJSON},
		{"Broadcasts.Test", func(c *Client) (any, error) {
			return c.Broadcasts.Test(ctx, "bc_1", &TestBroadcastParams{To: []string{"me@acme.com", "you@acme.com"}})
		}, "POST", "/v1/broadcasts/bc_1/test", `{"to":["me@acme.com","you@acme.com"]}`, broadcastTestJSON},
		{"Broadcasts.ListRecipients", func(c *Client) (any, error) {
			return c.Broadcasts.ListRecipients(ctx, "bc_1", &ListBroadcastRecipientsParams{Status: "bounced"})
		}, "GET", "/v1/broadcasts/bc_1/recipients?status=bounced", "", listJSON(recipientJSON)},

		{"Automations.Create", func(c *Client) (any, error) {
			return c.Automations.Create(ctx, &CreateAutomationParams{Name: "Welcome series", Trigger: &AutomationTrigger{Type: "event", EventName: "user.created"},
				Steps: []AutomationStep{{Key: "wait", Type: "delay", Config: json.RawMessage(`{"duration":"3 days"}`)}}, Status: "active"})
		}, "POST", "/v1/automations", `{"name":"Welcome series","trigger":{"type":"event","event_name":"user.created"},"steps":[{"key":"wait","type":"delay","config":{"duration":"3 days"}}],"status":"active"}`, automationJSON},
		{"Automations.List", func(c *Client) (any, error) {
			return c.Automations.List(ctx, &ListAutomationsParams{Status: "active"})
		}, "GET", "/v1/automations?status=active", "", listJSON(automationJSON)},
		{"Automations.Get", func(c *Client) (any, error) { return c.Automations.Get(ctx, "aut_1") }, "GET", "/v1/automations/aut_1", "", automationJSON},
		{"Automations.Update", func(c *Client) (any, error) {
			return c.Automations.Update(ctx, "aut_1", &UpdateAutomationParams{Name: String("Onboarding")})
		}, "PATCH", "/v1/automations/aut_1", `{"name":"Onboarding"}`, automationJSON},
		{"Automations.Update exit events", func(c *Client) (any, error) {
			return c.Automations.Update(ctx, "aut_1", &UpdateAutomationParams{ExitEvents: &[]AutomationExitEvent{{EventName: "order.paid"}}})
		}, "PATCH", "/v1/automations/aut_1", `{"exit_events":[{"event_name":"order.paid"}]}`, automationJSON},
		{"Automations.Update without exit events", func(c *Client) (any, error) {
			return c.Automations.Update(ctx, "aut_1", &UpdateAutomationParams{ExitEvents: &[]AutomationExitEvent{}})
		}, "PATCH", "/v1/automations/aut_1", `{"exit_events":[]}`, automationJSON},
		{"Automations.Update without exit condition", func(c *Client) (any, error) {
			return c.Automations.Update(ctx, "aut_1", &UpdateAutomationParams{ExitCondition: json.RawMessage("null")})
		}, "PATCH", "/v1/automations/aut_1", `{"exit_condition":null}`, automationJSON},
		{"Automations.Delete", func(c *Client) (any, error) { return nil, c.Automations.Delete(ctx, "aut_1") }, "DELETE", "/v1/automations/aut_1", "", deletedJSON},
		{"Automations.Duplicate", func(c *Client) (any, error) { return c.Automations.Duplicate(ctx, "aut_1") }, "POST", "/v1/automations/aut_1/duplicate", "", automationJSON},
		{"Automations.Activate", func(c *Client) (any, error) { return c.Automations.Activate(ctx, "aut_1") }, "POST", "/v1/automations/aut_1/activate", "", automationJSON},
		{"Automations.Pause", func(c *Client) (any, error) { return c.Automations.Pause(ctx, "aut_1") }, "POST", "/v1/automations/aut_1/pause", "", automationJSON},
		{"Automations.TestStep", func(c *Client) (any, error) {
			return c.Automations.TestStep(ctx, "aut_1", "upgrade", &TestAutomationStepParams{To: []string{"me@acme.com"}, Payload: map[string]any{"plan": "free"}})
		}, "POST", "/v1/automations/aut_1/steps/upgrade/test", `{"to":["me@acme.com"],"payload":{"plan":"free"}}`, broadcastTestJSON},
		{"Automations.ListRuns", func(c *Client) (any, error) {
			return c.Automations.ListRuns(ctx, "aut_1", &ListAutomationRunsParams{Status: []string{"running", "failed"}, Limit: 5})
		}, "GET", "/v1/automations/aut_1/runs?limit=5&status=running%2Cfailed", "", listJSON(runJSON)},
		{"Automations.GetRun", func(c *Client) (any, error) { return c.Automations.GetRun(ctx, "aut_1", "run_1") }, "GET", "/v1/automations/aut_1/runs/run_1", "", runJSON},
		{"Automations.CancelRun", func(c *Client) (any, error) { return c.Automations.CancelRun(ctx, "aut_1", "run_1") }, "POST", "/v1/automations/aut_1/runs/run_1/cancel", "", runJSON},
		{"Automations.RetryRun", func(c *Client) (any, error) { return c.Automations.RetryRun(ctx, "aut_1", "run_1") }, "POST", "/v1/automations/aut_1/runs/run_1/retry", "", runJSON},

		{"Events.Send", func(c *Client) (any, error) {
			return c.Events.Send(ctx, &SendEventParams{Event: "user.created", ContactID: "con_1", Payload: map[string]any{"plan": "pro"}})
		}, "POST", "/v1/events/send", `{"event":"user.created","contact_id":"con_1","payload":{"plan":"pro"}}`, sendEventJSON},
		{"Events.Create", func(c *Client) (any, error) {
			return c.Events.Create(ctx, &CreateEventParams{Name: "user.created", Schema: map[string]string{"plan": "string"}})
		}, "POST", "/v1/events", `{"name":"user.created","schema":{"plan":"string"}}`, customEventJSON},
		{"Events.List", func(c *Client) (any, error) { return c.Events.List(ctx) }, "GET", "/v1/events", "", listJSON(customEventJSON)},
		{"Events.Get by name", func(c *Client) (any, error) { return c.Events.Get(ctx, "user.created") }, "GET", "/v1/events/user.created", "", customEventJSON},
		{"Events.Update removing the schema", func(c *Client) (any, error) {
			return c.Events.Update(ctx, "user.created", &UpdateEventParams{})
		}, "PATCH", "/v1/events/user.created", `{"schema":null}`, customEventJSON},
		{"Events.Delete", func(c *Client) (any, error) { return nil, c.Events.Delete(ctx, "cev_1") }, "DELETE", "/v1/events/cev_1", "", deletedJSON},

		{"Analytics.Get", func(c *Client) (any, error) { return c.Analytics.Get(ctx, nil) }, "GET", "/v1/analytics", "", analyticsReportJSON},
		{"Analytics.Get filtered", func(c *Client) (any, error) {
			return c.Analytics.Get(ctx, &AnalyticsParams{From: "2026-12-01", To: "2026-12-01", TZ: "Asia/Jakarta", Status: "delivered", Source: "api", Stream: "receipts", Domain: "acme.com", Tag: "category:receipt", TemplateID: "tmpl_1"})
		}, "GET", "/v1/analytics?domain=acme.com&from=2026-12-01&source=api&status=delivered&stream=receipts&tag=category%3Areceipt&template_id=tmpl_1&to=2026-12-01&tz=Asia%2FJakarta", "", analyticsReportJSON},
		{"Analytics.Get days", func(c *Client) (any, error) { return c.Analytics.Get(ctx, &AnalyticsParams{Days: 7}) }, "GET", "/v1/analytics?days=7", "", analyticsReportJSON},

		{"APIKeys.Create", func(c *Client) (any, error) {
			return c.APIKeys.Create(ctx, &CreateAPIKeyParams{Name: "Billing service", Scope: "sending_access", Environment: "live", ExpiresInDays: 90, DomainID: "dom_1", Stream: "receipts"})
		}, "POST", "/v1/api-keys", `{"name":"Billing service","scope":"sending_access","environment":"live","expires_in_days":90,"domain_id":"dom_1","stream":"receipts"}`, createdAPIKeyJSON},
		{"APIKeys.Create minimal", func(c *Client) (any, error) {
			return c.APIKeys.Create(ctx, &CreateAPIKeyParams{Name: "CI"})
		}, "POST", "/v1/api-keys", `{"name":"CI"}`, createdAPIKeyJSON},
		{"APIKeys.List", func(c *Client) (any, error) { return c.APIKeys.List(ctx, &ListParams{Limit: 10}) }, "GET", "/v1/api-keys?limit=10", "", listJSON(apiKeyJSON)},
		{"APIKeys.Pause", func(c *Client) (any, error) { return c.APIKeys.Pause(ctx, "key_1") }, "POST", "/v1/api-keys/key_1/pause", "", apiKeyJSON},
		{"APIKeys.Resume", func(c *Client) (any, error) { return c.APIKeys.Resume(ctx, "key_1") }, "POST", "/v1/api-keys/key_1/resume", "", apiKeyJSON},
		{"APIKeys.Revoke", func(c *Client) (any, error) { return c.APIKeys.Revoke(ctx, "key_1") }, "POST", "/v1/api-keys/key_1/revoke", "", apiKeyJSON},
		{"APIKeys.Delete", func(c *Client) (any, error) { return nil, c.APIKeys.Delete(ctx, "key_1") }, "DELETE", "/v1/api-keys/key_1", "", deletedJSON},

		{"Credits.Get", func(c *Client) (any, error) { return c.Credits.Get(ctx, nil) }, "GET", "/v1/credits", "", creditsJSON},
		{"Credits.Get with a time zone", func(c *Client) (any, error) {
			return c.Credits.Get(ctx, &CreditsParams{TZ: "Asia/Jakarta"})
		}, "GET", "/v1/credits?tz=Asia%2FJakarta", "", creditsJSON},
		{"Credits.Get without an expiry", func(c *Client) (any, error) { return c.Credits.Get(ctx, &CreditsParams{}) }, "GET", "/v1/credits", "", `{"plan":{"id":"free","next":"","ends_at":null,"emails":0,"used":0,"resets_at":null,"unpaid_since":null},"credit_balance":0,"next_expiry":null,"live_sent_24h":0,"monthly_usage":[]}`},
		{"Credits.ListLedger", func(c *Client) (any, error) {
			return c.Credits.ListLedger(ctx, &ListParams{Limit: 50, Offset: 50})
		}, "GET", "/v1/credits/ledger?limit=50&offset=50", "", listJSON(ledgerEntryJSON)},

		{"Workspaces.Usage", func(c *Client) (any, error) { return c.Workspaces.Usage(ctx) }, "GET", "/v1/workspaces/usage", "", workspaceUsageJSON},
		{"Workspaces.ListAuditLog", func(c *Client) (any, error) {
			return c.Workspaces.ListAuditLog(ctx, &AuditLogParams{Type: "account", Days: 7, Limit: 50})
		}, "GET", "/v1/workspaces/audit-log?days=7&limit=50&type=account", "",
			listJSON(`{"id":"aud_1","actor_type":"user","actor_id":"usr_1","actor_name":"Ann","actor_email":"ann@acme.com","action":"account.signed_in","target_id":"","target_name":"","detail":{"method":"password"},"created_at":"2026-12-23T10:00:00Z"}`)},
	}

	api := newFakeAPI(t)
	client := api.client()
	for _, r := range routes {
		t.Run(r.name, func(t *testing.T) {
			api.answer(200, r.response)
			got, err := r.invoke(client)
			if err != nil {
				t.Fatal(err)
			}
			c := api.only(t)
			if c.Method != r.method || c.RequestURI != r.uri {
				t.Errorf("request = %s %s, want %s %s", c.Method, c.RequestURI, r.method, r.uri)
			}
			if c.Header.Get("Authorization") != "Bearer "+testKey || c.Header.Get("User-Agent") != "postilon-go/1.26.0" {
				t.Errorf("headers = %v", c.Header)
			}
			if _, ok := c.Header["Idempotency-Key"]; ok {
				t.Error("Idempotency-Key sent")
			}
			if r.body == "" {
				if len(c.Body) != 0 || c.Header.Get("Content-Type") != "" {
					t.Errorf("body %q with Content-Type %q, want none", c.Body, c.Header.Get("Content-Type"))
				}
			} else {
				if !sameJSON(t, c.Body, []byte(r.body)) {
					t.Errorf("body = %s, want %s", c.Body, r.body)
				}
				if ct := c.Header.Get("Content-Type"); ct != "application/json" {
					t.Errorf("Content-Type = %q", ct)
				}
			}
			if got == nil { // a delete
				return
			}
			encoded, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			if !sameJSON(t, encoded, []byte(r.response)) {
				t.Errorf("decoded response encodes as\n%s\nwant\n%s", encoded, r.response)
			}
		})
	}
}

func TestDecodedTypes(t *testing.T) {
	api := newFakeAPI(t)
	client := api.client()
	ctx := context.Background()

	api.answer(200, emailJSON)
	email, err := client.Emails.Get(ctx, "msg_1")
	if err != nil {
		t.Fatal(err)
	}
	if string(email.Attachments[0].Content) != "%PDF-" || email.Events[0].OccurredAt != time.Date(2026, 10, 25, 10, 0, 3, 0, time.UTC) || !email.DKIMSigned || email.Source != "api" || email.Stream != "receipts" {
		t.Errorf("email = %+v", email)
	}

	api.answer(200, verificationJSON)
	v, err := client.Domains.Verify(ctx, "dom_1")
	if err != nil {
		t.Fatal(err)
	}
	if v.DNSVerification.Mode != "verified" || v.DNSVerification.InboundMXFoundInDNS == nil || *v.DNSVerification.InboundMXFoundInDNS ||
		v.Domain.InboundRecord == nil || *v.Domain.InboundRecord.Priority != 10 || v.Domain.DNSRecords[0].Priority != nil {
		t.Errorf("verification = %+v", v)
	}

	api.answer(200, inboundJSON)
	in, err := client.Inbound.Get(ctx, "inb_1")
	if err != nil {
		t.Fatal(err)
	}
	if in.Headers["Subject"][0] != "Re: Receipt" || in.Attachments[0].Size != 48213 || !in.Spam || in.ContentPurgedAt == nil {
		t.Errorf("inbound = %+v", in)
	}

	api.answer(200, templateJSON)
	tmpl, err := client.Templates.Get(ctx, "tmpl_1")
	if err != nil {
		t.Fatal(err)
	}
	if tmpl.Status != "published" || tmpl.PublishedAt == nil || tmpl.Alias == nil || *tmpl.Alias != "welcome" || !tmpl.HasUnpublishedVersions || tmpl.Variables[0].FallbackValue != "there" ||
		tmpl.Variables[1].Type != "number" || tmpl.Variables[1].FallbackValue != 19.9 || tmpl.Variables[2].FallbackValue != nil {
		t.Errorf("template = %+v", tmpl)
	}
}

// Values join Variables in every request that takes them, and a list comes back as its JSON text.
func TestVariableValues(t *testing.T) {
	items := map[string]any{"items": []any{map[string]any{"name": "Shirt"}}, "n": 2}
	variables := map[string]string{"n": "1", "name": "Jane"}
	want := `"variables":{"items":[{"name":"Shirt"}],"n":2,"name":"Jane"}`
	for body, expected := range map[any]string{
		&SendEmailParams{From: "a@acme.com", To: []string{"b@example.com"}, Variables: variables, Values: items}:                                     `{"from":"a@acme.com","to":["b@example.com"],` + want + `}`,
		&TemplateRef{ID: "tmpl_1", Variables: variables, Values: items}:                                                                              `{"id":"tmpl_1",` + want + `}`,
		&SendBatchParams{From: "a@acme.com", Batch: []BatchEmail{{To: "b@example.com", Variables: variables, Values: items}, {To: "c@example.com"}}}: `{"from":"a@acme.com","batch":[{"to":"b@example.com",` + want + `},{"to":"c@example.com"}]}`,
	} {
		if got, err := json.Marshal(body); err != nil || !sameJSON(t, got, []byte(expected)) {
			t.Errorf("body = %s %v, want %s", got, err, expected)
		}
	}
	var email Email
	if err := json.Unmarshal([]byte(`{"id":"msg_1",`+want+`}`), &email); err != nil || email.Variables["items"] != `[{"name":"Shirt"}]` || email.Variables["name"] != "Jane" {
		t.Errorf("email = %+v %v", email.Variables, err)
	}
}

func TestErrors(t *testing.T) {
	send := func(c *Client) error {
		_, err := c.Emails.Send(context.Background(), &SendEmailParams{From: "a@acme.com", To: []string{"b@example.com"}, Subject: "s"})
		return err
	}
	tests := []struct {
		name   string
		status int
		header http.Header
		body   string
		want   Error
	}{
		{"code and message", 403, nil,
			`{"error":{"code":"domain_not_verified","message":"Sender domain acme.com is not verified in this workspace."}}`,
			Error{Status: 403, Code: "domain_not_verified", Message: "Sender domain acme.com is not verified in this workspace."}},
		{"rate limit reset", 429, http.Header{"X-Ratelimit-Limit": {"100"}, "X-Ratelimit-Remaining": {"0"}, "X-Ratelimit-Reset": {"1761386404"}},
			`{"error":{"code":"rate_limit_exceeded","message":"Rate limit of 100 requests per second exceeded."}}`,
			Error{Status: 429, Code: "rate_limit_exceeded", Message: "Rate limit of 100 requests per second exceeded.", RateLimitReset: 1761386404}},
		{"no reset for daily limit", 429, http.Header{"X-Ratelimit-Reset": {"1761386404"}},
			`{"error":{"code":"daily_limit_reached","message":"Daily limit reached."}}`,
			Error{Status: 429, Code: "daily_limit_reached", Message: "Daily limit reached."}},
		{"non-JSON body", 502, http.Header{"Content-Type": {"text/html"}}, "<html>Bad gateway</html>",
			Error{Status: 502, Code: "http_error", Message: "HTTP 502"}},
		{"stream restricted", 403, nil,
			`{"error":{"code":"stream_restricted","message":"This API key is restricted to the stream receipts."}}`,
			Error{Status: 403, Code: "stream_restricted", Message: "This API key is restricted to the stream receipts."}},
		{"template not published", 422, nil,
			`{"error":{"code":"template_not_published","message":"The template tmpl_1 has not been published."}}`,
			Error{Status: 422, Code: "template_not_published", Message: "The template tmpl_1 has not been published."}},
		{"code that is not a string", 500, nil, `{"error":{"code":5,"message":"x"}}`,
			Error{Status: 500, Code: "http_error", Message: "HTTP 500"}},
		{"empty message", 400, nil, `{"error":{"code":"validation_error","message":""}}`,
			Error{Status: 400, Code: "validation_error", Message: "HTTP 400"}},
	}
	api := newFakeAPI(t)
	client := api.client()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api.setRespond(func(call) (int, http.Header, string) { return tt.status, tt.header, tt.body })
			err := send(client)
			var perr *Error
			if !errors.As(err, &perr) {
				t.Fatalf("err = %#v, want *Error", err)
			}
			if *perr != tt.want {
				t.Errorf("err = %+v, want %+v", *perr, tt.want)
			}
			api.only(t)
		})
	}

	msg := (&Error{Status: 403, Code: "domain_not_verified", Message: "Not verified."}).Error()
	if msg != "postilon: 403 domain_not_verified: Not verified." {
		t.Errorf("Error() = %q", msg)
	}
}

func TestNetworkErrorsPassThrough(t *testing.T) {
	api := newFakeAPI(t)
	client := api.client()
	api.Close()
	_, err := client.Emails.Get(context.Background(), "msg_1")
	var urlErr *url.Error
	var perr *Error
	if !errors.As(err, &urlErr) || errors.As(err, &perr) {
		t.Errorf("err = %#v, want the http.Client's *url.Error", err)
	}
}

func TestContextCancel(t *testing.T) {
	api := newFakeAPI(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := api.client().Emails.Get(ctx, "msg_1")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

func TestInboundDownloads(t *testing.T) {
	api := newFakeAPI(t)
	payload := []byte{0, 255, 1, 128}
	message := []byte("Subject: hi\r\n\r\nGrüße")
	api.setRespond(func(c call) (int, http.Header, string) {
		if c.Path == "/v1/inbound/inb_1/raw" {
			return 200, http.Header{"Content-Type": {"message/rfc822"}}, string(message)
		}
		return 200, http.Header{"Content-Type": {"application/octet-stream"}}, string(payload)
	})
	client := api.client()

	got, err := client.Inbound.Attachment(context.Background(), "inb_1", 2)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, payload) {
		t.Errorf("attachment = %v, want %v", got, payload)
	}
	if c := api.only(t); c.Method != "GET" || c.RequestURI != "/v1/inbound/inb_1/attachments/2" {
		t.Errorf("request = %s %s", c.Method, c.RequestURI)
	}

	raw, err := client.Inbound.Raw(context.Background(), "inb_1")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(raw, message) {
		t.Errorf("raw = %q, want %q", raw, message)
	}
	if c := api.only(t); c.RequestURI != "/v1/inbound/inb_1/raw" {
		t.Errorf("request URI = %s", c.RequestURI)
	}
}

func TestZoneFile(t *testing.T) {
	api := newFakeAPI(t)
	zone := "bounces.acme.com. 3600 IN CNAME feedback.postilon.com.\n"
	api.setRespond(func(call) (int, http.Header, string) {
		return 200, http.Header{"Content-Type": {"text/plain"}}, zone
	})
	got, err := api.client().Domains.ZoneFile(context.Background(), "dom_1")
	if err != nil || string(got) != zone {
		t.Fatalf("zone file %q, %v", got, err)
	}
	if c := api.only(t); c.Method != "GET" || c.RequestURI != "/v1/domains/dom_1/zone-file" {
		t.Errorf("request = %s %s", c.Method, c.RequestURI)
	}
}

func TestExportEmailsCSV(t *testing.T) {
	api := newFakeAPI(t)
	csv := "id,from,to,subject,status,stream,transport,dkim_signed,credits_used,created_at\nmsg_1,a@acme.com,b@example.com,Hi,delivered,transactional,rest_api,true,1,2026-12-20T09:00:00Z\n"
	api.setRespond(func(call) (int, http.Header, string) {
		return 200, http.Header{"Content-Type": {"text/csv"}}, csv
	})
	got, err := api.client().Emails.ExportCSV(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != csv {
		t.Errorf("CSV = %q, want %q", got, csv)
	}
	if c := api.only(t); c.Method != "GET" || c.RequestURI != "/v1/emails/export.csv" || len(c.Body) != 0 {
		t.Errorf("request = %s %s, body %q", c.Method, c.RequestURI, c.Body)
	}
}

func TestExportFilteredEmailsCSV(t *testing.T) {
	api := newFakeAPI(t)
	api.setRespond(func(call) (int, http.Header, string) { return 200, nil, "id\n" })
	if _, err := api.client().Emails.ExportCSV(context.Background(), &ListEmailsParams{Limit: 5, Status: "bounced", Days: 30, Tag: "category:receipt", TemplateID: "tmpl_1", Recipient: "jane@example.com"}); err != nil {
		t.Fatal(err)
	}
	if c := api.only(t); c.RequestURI != "/v1/emails/export.csv?days=30&recipient=jane%40example.com&status=bounced&tag=category%3Areceipt&template_id=tmpl_1" {
		t.Errorf("request = %s", c.RequestURI)
	}
}

func TestExportBroadcastRecipientsCSV(t *testing.T) {
	api := newFakeAPI(t)
	csv := "email,status\njane@example.com,delivered\n"
	api.setRespond(func(call) (int, http.Header, string) { return 200, http.Header{"Content-Type": {"text/csv"}}, csv })
	got, err := api.client().Broadcasts.ExportRecipientsCSV(context.Background(), "bc_1")
	if err != nil || string(got) != csv {
		t.Fatalf("CSV = %q, %v", got, err)
	}
	if c := api.only(t); c.Method != "GET" || c.RequestURI != "/v1/broadcasts/bc_1/recipients/export.csv" {
		t.Errorf("request = %s %s", c.Method, c.RequestURI)
	}
}

func TestWebhookStreams(t *testing.T) {
	api := newFakeAPI(t)
	api.answer(200, `{"id":"wh_1","streams":["receipts"]}`)
	w, err := api.client().Webhooks.Update(context.Background(), "wh_1", &UpdateWebhookParams{Streams: &[]string{}})
	if err != nil || len(w.Streams) != 1 {
		t.Fatalf("webhook = %+v, %v", w, err)
	}
	if c := api.only(t); string(c.Body) != `{"streams":[]}` {
		t.Errorf("body = %s", c.Body)
	}
}

func TestListEmailEvents(t *testing.T) {
	api := newFakeAPI(t)
	api.setRespond(func(call) (int, http.Header, string) {
		return 200, nil, `{"object":"list","data":[{"id":"evt_1","type":"email.delivered","created_at":"2026-12-24T09:00:00Z","workspace_id":"ws_1","data":{"email_id":"msg_1"}}],"has_more":true,"next_cursor":"cur_2"}`
	})
	page, err := api.client().Emails.ListEvents(context.Background(), &ListEmailEventsParams{After: "cur_1", Types: []string{"email.delivered", "email.bounced"}, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 1 || page.Data[0].Type != "email.delivered" || !page.HasMore || page.NextCursor != "cur_2" {
		t.Errorf("page = %+v", page)
	}
	if c := api.only(t); c.RequestURI != "/v1/emails/events?after=cur_1&limit=1&type=email.delivered%2Cemail.bounced" {
		t.Errorf("request = %s", c.RequestURI)
	}
}

func TestInboundContentPurged(t *testing.T) {
	api := newFakeAPI(t)
	api.answer(410, `{"error":{"code":"content_purged","message":"Deleted after 30 days."}}`)
	_, err := api.client().Inbound.Attachment(context.Background(), "inb_1", 0)
	var perr *Error
	if !errors.As(err, &perr) || perr.Status != 410 || perr.Code != "content_purged" {
		t.Errorf("err = %v, want 410 content_purged", err)
	}
}

func TestWebhookEventData(t *testing.T) {
	body := []byte(`{"id":"evt_7","type":"email.received","created_at":"2026-10-27T09:14:02Z","workspace_id":"ws_1","data":{"inbound_id":"inb_1","from":"jane@example.com","to":["support@reply.acme.com"],"cc":[],"reply_to":"","recipient":"support@reply.acme.com","subject":"Re: Receipt","message_id":"<a@example.com>","in_reply_to":"<msg_1@acme.com>","text":"Thanks","html":"<p>Thanks</p>","body_truncated":false,"attachments":[{"filename":"photo.jpg","content_type":"image/jpeg","size":48213}],"auth":{"spf":"pass","dkim":"pass","dmarc":"fail"},"spam":true,"received_at":"2026-10-27T09:14:02Z"}}`)
	var event WebhookEvent
	if err := json.Unmarshal(body, &event); err != nil {
		t.Fatal(err)
	}
	var data InboundEventData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		t.Fatal(err)
	}
	if event.Type != "email.received" || data.InboundID != "inb_1" || data.Auth.DMARC != "fail" || !data.Spam || data.Attachments[0].Size != 48213 {
		t.Errorf("event = %+v, data = %+v", event, data)
	}

	body = []byte(`{"id":"evt_2","type":"email.bounced","created_at":"2026-10-25T10:00:03Z","workspace_id":"ws_1","data":{"email_id":"msg_1","from":"a@acme.com","to":["jane@example.com"],"subject":"Hi","recipient":"jane@example.com","status":"bounced","metadata":{"reason":"suppressed"},"tags":null,"stream":"receipts"}}`)
	if err := json.Unmarshal(body, &event); err != nil {
		t.Fatal(err)
	}
	var emailData EmailEventData
	if err := json.Unmarshal(event.Data, &emailData); err != nil {
		t.Fatal(err)
	}
	if emailData.EmailID != "msg_1" || emailData.Metadata["reason"] != "suppressed" || emailData.Status != "bounced" || emailData.Stream != "receipts" {
		t.Errorf("data = %+v", emailData)
	}

	threadJSON := `{"object":"inbox_thread","id":"thr_1","inbox_id":"ibx_1","subject":"Question about my invoice","folder":"inbox","labels":[],"read":false,"assignee_email":null,"from":"Jane Doe <jane@example.com>","to":["support@reply.acme.com"],"email_count":1,"unread_count":1,"has_attachment":true,"snippet":"Hi","received_at":"2026-12-20T09:14:02Z","created_at":"2026-12-20T09:14:02Z"}`
	for _, tc := range []struct {
		body  string
		check func(d InboxEventData) bool
	}{
		{`{"id":"evt_3","type":"inbox.email.received","created_at":"2026-12-20T09:14:02Z","workspace_id":"ws_1","data":{"source":"system","inbox_id":"ibx_1","thread_id":"thr_1","email_id":"inb_5","thread":` + threadJSON + `,"email":{"id":"inb_5","direction":"inbound","from":"Jane Doe <jane@example.com>","to":["support@reply.acme.com"],"cc":[],"bcc":[],"reply_to":[],"subject":"Question about my invoice","message_id":"<a@mail.example.com>","attachments":[{"index":0,"filename":"invoice.pdf","content_type":"application/pdf","size":48213}],"read":false,"received_at":"2026-12-20T09:14:02Z"}}}`,
			func(d InboxEventData) bool {
				return d.Source == "system" && d.ThreadID == "thr_1" && d.Thread != nil && d.Thread.UnreadCount == 1 && d.Email != nil && d.Email.Direction == "inbound" &&
					d.Email.Attachments[0].Size == 48213 && d.Email.ReceivedAt.Equal(time.Date(2026, 12, 20, 9, 14, 2, 0, time.UTC)) && d.Read == nil && d.Inbox == nil
			}},
		{`{"id":"evt_4","type":"inbox.thread.labels.updated","created_at":"2026-12-20T09:15:00Z","workspace_id":"ws_1","data":{"source":"api","inbox_id":"ibx_1","thread_id":"thr_1","thread":` + threadJSON + `,"added":[{"id":"lbl_1","name":"Billing","color":"#F76B15","created_at":"2026-12-01T09:00:00Z"}],"removed":[{"id":"lbl_2","name":"Urgent","color":"#E5484D","created_at":"2026-12-01T09:00:00Z"}]}}`,
			func(d InboxEventData) bool {
				return d.Source == "api" && d.Added[0].Name == "Billing" && d.Removed[0].ID == "lbl_2" && d.Email == nil
			}},
		{`{"id":"evt_5","type":"inbox.thread.folder.updated","created_at":"2026-12-20T09:15:00Z","workspace_id":"ws_1","data":{"source":"dashboard","inbox_id":"ibx_1","thread_id":"thr_1","thread":` + threadJSON + `,"from":"inbox","to":"archive"}}`,
			func(d InboxEventData) bool { return d.From == "inbox" && d.To == "archive" }},
		{`{"id":"evt_6","type":"inbox.thread.read.updated","created_at":"2026-12-20T09:15:00Z","workspace_id":"ws_1","data":{"source":"api","inbox_id":"ibx_1","thread_id":"thr_1","thread":` + threadJSON + `,"read":true}}`,
			func(d InboxEventData) bool { return d.Read != nil && *d.Read }},
		{`{"id":"evt_7","type":"inbox.updated","created_at":"2026-12-20T09:15:00Z","workspace_id":"ws_1","data":{"source":"api","inbox_id":"ibx_1","inbox":{"object":"inbox","id":"ibx_1","domain_id":"dom_1","email_address":"support@reply.acme.com","name":"Support","from_name":"Acme","receiving":true,"unread":0,"last_received":null,"created_at":"2026-12-01T09:00:00Z","updated_at":"2026-12-20T09:15:00Z"}}}`,
			func(d InboxEventData) bool { return d.Inbox != nil && d.Inbox.FromName == "Acme" && d.Thread == nil }},
		{`{"id":"evt_8","type":"inbox.deleted","created_at":"2026-12-20T09:15:00Z","workspace_id":"ws_1","data":{"source":"api","inbox_id":"ibx_1"}}`,
			func(d InboxEventData) bool { return d.InboxID == "ibx_1" && d.Inbox == nil && d.ThreadID == "" }},
		{`{"id":"evt_9","type":"inbox.thread.assigned","created_at":"2026-12-22T09:15:00Z","workspace_id":"ws_1","data":{"source":"api","inbox_id":"ibx_1","thread_id":"thr_1","thread":` + threadJSON + `,"assignee_email":"ann@acme.com","previous_assignee_email":"bob@acme.com","assigned_by_email":"bob@acme.com"}}`,
			func(d InboxEventData) bool {
				return d.AssigneeEmail == "ann@acme.com" && d.PreviousAssigneeEmail == "bob@acme.com" && d.AssignedByEmail == "bob@acme.com"
			}},
		{`{"id":"evt_10","type":"inbox.draft.sent","created_at":"2026-12-22T09:15:00Z","workspace_id":"ws_1","data":{"source":"dashboard","inbox_id":"ibx_1","draft_id":"drf_1","thread_id":"thr_1","thread":` + threadJSON + `,"email_id":"msg_1","draft":{"id":"drf_1","type":"reply","thread_id":"thr_1","reply_to_email_id":"inb_1","reply_all":false,"to":["jane@example.com"],"cc":[],"bcc":[],"subject":"","created_at":"2026-12-22T09:14:00Z","updated_at":"2026-12-22T09:14:30Z"}}}`,
			func(d InboxEventData) bool {
				return d.DraftID == "drf_1" && d.EmailID == "msg_1" && d.Draft != nil && *d.Draft.ReplyToEmailID == "inb_1"
			}},
	} {
		var event WebhookEvent
		if err := json.Unmarshal([]byte(tc.body), &event); err != nil {
			t.Fatal(err)
		}
		var data InboxEventData
		if err := json.Unmarshal(event.Data, &data); err != nil {
			t.Fatal(err)
		}
		if !tc.check(data) {
			t.Errorf("%s: data = %+v", event.Type, data)
		}
		if again, _ := json.Marshal(data); !sameJSON(t, again, event.Data) {
			t.Errorf("%s: data encodes as %s", event.Type, again)
		}
	}
}

func TestContactStepConfigs(t *testing.T) {
	api := newFakeAPI(t)
	api.answer(200, automationJSON)
	join, _ := json.Marshal(AddToSegmentStepConfig{SegmentID: "seg_1"})
	mark, _ := json.Marshal(ContactUpdateStepConfig{FirstName: String("Ann"), Unsubscribed: Bool(false), Properties: map[string]any{"plan": "pro", "seats": 3, "trial_ends": nil}})
	_, err := api.client().Automations.Update(context.Background(), "aut_1", &UpdateAutomationParams{Steps: []AutomationStep{
		{Key: "join", Type: "add_to_segment", Config: join},
		{Key: "mark", Type: "contact_update", Config: mark},
	}})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"steps":[{"key":"join","type":"add_to_segment","config":{"segment_id":"seg_1"}},` +
		`{"key":"mark","type":"contact_update","config":{"first_name":"Ann","unsubscribed":false,"properties":{"plan":"pro","seats":3,"trial_ends":null}}}]}`
	if c := api.only(t); !sameJSON(t, c.Body, []byte(want)) {
		t.Errorf("body = %s", c.Body)
	}
}

func TestMoreStepConfigs(t *testing.T) {
	api := newFakeAPI(t)
	api.answer(200, automationJSON)
	once, _ := json.Marshal(SkipRepeatsStepConfig{Skip: "for", Duration: "7 days"})
	always, _ := json.Marshal(SkipRepeatsStepConfig{Skip: "always"})
	wait, _ := json.Marshal(WaitForEventStepConfig{EventName: "order.paid", Timeout: "1 day",
		FilterRule: json.RawMessage(`{"type":"rule","field":"event.order_id","operator":"eq","value":{"var":"event.order_id"}}`)})
	save, _ := json.Marshal(ContactUpdateStepConfig{Properties: map[string]any{"plan": AutomationVariable{Var: "event.plan"}}})
	name, _ := json.Marshal(map[string]any{"first_name": AutomationVariable{Var: "event.first_name"}})
	topic, _ := json.Marshal(TopicUpdateStepConfig{TopicID: "top_1", Subscription: "opt_out"})
	_, err := api.client().Automations.Update(context.Background(), "aut_1", &UpdateAutomationParams{Steps: []AutomationStep{
		{Key: "once", Type: "skip_repeats", Config: once},
		{Key: "first", Type: "skip_repeats", Config: always},
		{Key: "wait", Type: "wait_for_event", Config: wait},
		{Key: "save", Type: "contact_update", Config: save},
		{Key: "name", Type: "contact_update", Config: name},
		{Key: "stop", Type: "topic_update", Config: topic},
		{Key: "remove", Type: "contact_delete", Config: json.RawMessage(`{}`)},
	}})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"steps":[{"key":"once","type":"skip_repeats","config":{"skip":"for","duration":"7 days"}},` +
		`{"key":"first","type":"skip_repeats","config":{"skip":"always"}},` +
		`{"key":"wait","type":"wait_for_event","config":{"event_name":"order.paid","timeout":"1 day","filter_rule":{"type":"rule","field":"event.order_id","operator":"eq","value":{"var":"event.order_id"}}}},` +
		`{"key":"save","type":"contact_update","config":{"properties":{"plan":{"var":"event.plan"}}}},` +
		`{"key":"name","type":"contact_update","config":{"first_name":{"var":"event.first_name"}}},` +
		`{"key":"stop","type":"topic_update","config":{"topic_id":"top_1","subscription":"opt_out"}},` +
		`{"key":"remove","type":"contact_delete","config":{}}]}`
	if c := api.only(t); !sameJSON(t, c.Body, []byte(want)) {
		t.Errorf("body = %s", c.Body)
	}
}

func TestIdempotencyKeys(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name     string
		invoke   func(*Client) error
		uri      string
		response string
	}{
		{"Emails.Resend", func(c *Client) error {
			_, err := c.Emails.Resend(ctx, "msg_1", &ResendEmailParams{IdempotencyKey: "signup-usr_123"})
			return err
		}, "/v1/emails/msg_1/resend", `{"id":"msg_2"}`},
		{"Events.Send", func(c *Client) error {
			_, err := c.Events.Send(ctx, &SendEventParams{Event: "user.created", Email: "jane@example.com", IdempotencyKey: "signup-usr_123"})
			return err
		}, "/v1/events/send", sendEventJSON},
		{"Inboxes.SendEmail", func(c *Client) error {
			_, err := c.Inboxes.SendEmail(ctx, "ibx_1", &SendInboxEmailParams{To: []string{"jane@example.com"}, Subject: "Hi", Text: "Hi", IdempotencyKey: "signup-usr_123"})
			return err
		}, "/v1/inboxes/ibx_1/emails", inboxEmailJSON},
		{"Inboxes.Reply", func(c *Client) error {
			_, err := c.Inboxes.Reply(ctx, "ibx_1", "thr_1", "inb_1", &ReplyParams{Text: "Hi", IdempotencyKey: "signup-usr_123"})
			return err
		}, "/v1/inboxes/ibx_1/threads/thr_1/emails/inb_1/reply", inboxEmailJSON},
	}
	api := newFakeAPI(t)
	client := api.client()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api.answer(202, tt.response)
			if err := tt.invoke(client); err != nil {
				t.Fatal(err)
			}
			c := api.only(t)
			if c.Method != "POST" || c.RequestURI != tt.uri {
				t.Errorf("request = %s %s", c.Method, c.RequestURI)
			}
			if got := c.Header.Get("Idempotency-Key"); got != "signup-usr_123" {
				t.Errorf("Idempotency-Key = %q", got)
			}
			var body map[string]any
			if err := json.Unmarshal(c.Body, &body); err != nil {
				t.Fatal(err)
			}
			if _, ok := body["IdempotencyKey"]; ok {
				t.Errorf("the key is in the body: %s", c.Body)
			}
		})
	}
}

func TestSuppressionsAsCSV(t *testing.T) {
	api := newFakeAPI(t)
	api.answer(200, `{"rows":3,"added":2,"existing":1,"invalid":0}`)
	got, err := api.client().Suppressions.Import(context.Background(), &ImportSuppressionsParams{Content: []byte("email\njane@example.com\n"), Reason: "hard_bounce"})
	if err != nil || *got != (SuppressionImport{Rows: 3, Added: 2, Existing: 1}) {
		t.Fatalf("import = %+v, %v", got, err)
	}
	c := api.only(t)
	body := string(c.Body)
	if c.Method != "POST" || c.RequestURI != "/v1/suppressions/import" || !strings.Contains(body, `name="file"; filename="suppressions.csv"`) ||
		!strings.Contains(body, "name=\"reason\"\r\n\r\nhard_bounce\r\n") || strings.Contains(body, `name="stream"`) {
		t.Errorf("request = %s %s %s", c.Method, c.RequestURI, body)
	}

	api = newFakeAPI(t)
	api.answer(200, "email,reason,stream,created_at\n")
	csv, err := api.client().Suppressions.ExportCSV(context.Background())
	if err != nil || string(csv) != "email,reason,stream,created_at\n" || api.only(t).RequestURI != "/v1/suppressions/export.csv" {
		t.Errorf("export = %q, %v", csv, err)
	}
}

func TestImportContacts(t *testing.T) {
	api := newFakeAPI(t)
	api.answer(201, importJSON)
	csv := []byte("Email,First name,Plan\njane@example.com,Jane,pro\n")
	got, err := api.client().Contacts.Import(context.Background(), &ImportContactsParams{
		Filename:   "list.csv",
		Content:    csv,
		ColumnMap:  &ImportColumnMap{Email: "Email", FirstName: "First name", Properties: map[string]string{"plan": "Plan"}},
		OnConflict: "skip",
		Segments:   []SegmentRef{{ID: "seg_1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "imp_1" || got.Created != 6 || got.Invalid != 1 {
		t.Errorf("import = %+v", got)
	}

	c := api.only(t)
	if c.Method != "POST" || c.RequestURI != "/v1/contacts/imports" {
		t.Errorf("request = %s %s", c.Method, c.RequestURI)
	}
	mediaType, params, err := mime.ParseMediaType(c.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		t.Fatalf("Content-Type = %q", c.Header.Get("Content-Type"))
	}
	form, err := multipart.NewReader(bytes.NewReader(c.Body), params["boundary"]).ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	files := form.File["file"]
	if len(files) != 1 || files[0].Filename != "list.csv" {
		t.Fatalf("file = %+v", files)
	}
	f, err := files[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if content, _ := io.ReadAll(f); !bytes.Equal(content, csv) {
		t.Errorf("file content = %q", content)
	}
	want := map[string][]string{
		"column_map":  {`{"email":"Email","first_name":"First name","properties":{"plan":"Plan"}}`},
		"on_conflict": {"skip"},
		"segments":    {`[{"id":"seg_1"}]`},
	}
	if !reflect.DeepEqual(form.Value, want) {
		t.Errorf("fields = %v, want %v", form.Value, want)
	}

	// Without options, only the file is sent, under a default name.
	if _, err := api.client().Contacts.Import(context.Background(), &ImportContactsParams{Content: csv}); err != nil {
		t.Fatal(err)
	}
	c = api.only(t)
	_, params, _ = mime.ParseMediaType(c.Header.Get("Content-Type"))
	form, err = multipart.NewReader(bytes.NewReader(c.Body), params["boundary"]).ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(form.Value) != 0 || len(form.File["file"]) != 1 || form.File["file"][0].Filename != "contacts.csv" {
		t.Errorf("form = %+v", form)
	}

	if _, err := NewClient("", WithBaseURL(api.URL)).Contacts.Import(context.Background(), &ImportContactsParams{Content: csv}); !errors.Is(err, ErrMissingAPIKey) {
		t.Errorf("err = %v, want ErrMissingAPIKey", err)
	}
}

func TestDecodedMarketingTypes(t *testing.T) {
	api := newFakeAPI(t)
	client := api.client()
	ctx := context.Background()

	api.answer(200, `{"available":false,"hostname":null}`)
	tracking, err := client.Domains.GetTracking(ctx, "dom_1")
	if err != nil {
		t.Fatal(err)
	}
	if tracking.Hostname != "" || tracking.Available || tracking.Record != nil {
		t.Errorf("tracking = %+v", tracking)
	}

	api.answer(202, inboxEmailJSON)
	sent, err := client.Inboxes.SendEmail(ctx, "ibx_1", &SendInboxEmailParams{To: []string{"jane@example.com"}, Subject: "Hi", Text: "Hi"})
	if err != nil {
		t.Fatal(err)
	}
	if sent.ID != "msg_2" || sent.ThreadID != "thr_1" || sent.CreditsUsed != 1 {
		t.Errorf("sent = %+v", sent)
	}

	api.answer(200, broadcastJSON)
	b, err := client.Broadcasts.Get(ctx, "bc_1")
	if err != nil {
		t.Fatal(err)
	}
	if b.StatusReason != "card_required" || b.Stats == nil || b.Stats.Delivered != 38 || b.SentAt != nil || string(b.Design) != `{"blocks":[]}` {
		t.Errorf("broadcast = %+v", b)
	}

	api.answer(200, automationJSON)
	a, err := client.Automations.Get(ctx, "aut_1")
	if err != nil {
		t.Fatal(err)
	}
	if br := a.Steps[0].Branches; br == nil || br.ConditionMet[0].Key != "pro_welcome" || br.ConditionNotMet[1].Branches == nil || br.ConditionNotMet[1].Branches.ConditionMet == nil || a.Steps[0].Branches.ConditionNotMet[0].Branches != nil {
		t.Errorf("automation steps = %+v", a.Steps)
	}

	api.answer(200, runJSON)
	run, err := client.Automations.GetRun(ctx, "aut_1", "run_1")
	if err != nil {
		t.Fatal(err)
	}
	if run.Steps[0].Branch != "condition_met" || run.Steps[1].Branch != "" {
		t.Errorf("run steps = %+v", run.Steps)
	}

	api.answer(200, `{"id":"run_2","automation_id":"aut_1","contact_id":"con_1","email":"jane@example.com","status":"completed","current_step":"mark","payload":null,"steps":[`+
		`{"key":"join","type":"add_to_segment","status":"completed","segment_id":"seg_1","started_at":"2026-12-01T09:00:00Z","completed_at":"2026-12-01T09:00:00Z"},`+
		`{"key":"mark","type":"contact_update","status":"completed","changes":{"first_name":"Ann","properties":{"plan":"pro","trial_ends":null}},"started_at":"2026-12-01T09:00:00Z","completed_at":"2026-12-01T09:00:00Z"},`+
		`{"key":"again","type":"contact_update","status":"completed","reason":"no_change","started_at":"2026-12-01T09:00:00Z","completed_at":"2026-12-01T09:00:00Z"}],`+
		`"next_run_at":null,"started_at":"2026-12-01T09:00:00Z","completed_at":"2026-12-01T09:00:00Z","created_at":"2026-12-01T09:00:00Z"}`)
	run, err = client.Automations.GetRun(ctx, "aut_1", "run_2")
	if err != nil {
		t.Fatal(err)
	}
	if ch := run.Steps[1].Changes; run.Steps[0].SegmentID != "seg_1" || ch == nil || *ch.FirstName != "Ann" || ch.LastName != nil || ch.Unsubscribed != nil ||
		ch.Properties["plan"] != "pro" || ch.Properties["trial_ends"] != nil || len(ch.Properties) != 2 || run.Steps[2].Changes != nil || run.Steps[2].Reason != "no_change" {
		t.Errorf("run steps = %+v", run.Steps)
	}

	api.answer(200, `{"id":"run_3","automation_id":"aut_1","contact_id":"con_1","email":"jane@example.com","status":"running","current_step":"wait_again","payload":{},"steps":[`+
		`{"key":"wait","type":"wait_for_event","status":"completed","reason":"received","event_name":"payment.succeeded","until":"2026-12-04T09:00:00Z","started_at":"2026-12-01T09:00:00Z","completed_at":"2026-12-02T09:00:00Z"},`+
		`{"key":"stop","type":"topic_update","status":"completed","topic_id":"top_1","subscription":"opt_out","started_at":"2026-12-02T09:00:00Z","completed_at":"2026-12-02T09:00:00Z"},`+
		`{"key":"wait_again","type":"wait_for_event","status":"waiting","event_name":"order.shipped","until":"2026-12-05T09:00:00Z","started_at":"2026-12-02T09:00:00Z","completed_at":null}],`+
		`"wait_events":{"payment.succeeded":{"amount":42}},"next_run_at":"2026-12-05T09:00:00Z","started_at":"2026-12-01T09:00:00Z","completed_at":null,"created_at":"2026-12-01T09:00:00Z","retry_of":"run_1"}`)
	run, err = client.Automations.GetRun(ctx, "aut_1", "run_3")
	if err != nil {
		t.Fatal(err)
	}
	if st := run.Steps; st[0].Reason != "received" || st[0].EventName != "payment.succeeded" || st[2].Status != "waiting" || st[2].Until == nil || !st[2].Until.Equal(time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)) ||
		st[1].TopicID != "top_1" || st[1].Subscription != "opt_out" || run.WaitEvents["payment.succeeded"]["amount"] != float64(42) || run.RetryOf != "run_1" || run.RetriedRunID != "" {
		t.Errorf("run = %+v", run)
	}

	api.answer(200, contactJSON)
	contact, err := client.Contacts.Get(ctx, "jane@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if contact.Properties["seats"] != float64(5) || contact.Properties["plan"] != "pro" {
		t.Errorf("contact = %+v", contact)
	}

	api.answer(200, analyticsReportJSON)
	report, err := client.Analytics.Get(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Series[0].Date != "2026-12-01" || report.Series[0].Delivered != 9 || report.Rates.OpenRate != 44.4 || report.Domains[0].Rates.Bounced != 10 || report.Bounces.Suppressed != 2 {
		t.Errorf("report = %+v", report)
	}
}

func TestUpdateBroadcastABTest(t *testing.T) {
	for want, p := range map[string]UpdateBroadcastParams{
		`{"subject":"Hi"}`: {Subject: String("Hi")},
		`{"ab_test":{"subject":"Or this?","sample_percent":40}}`:              {ABTest: &BroadcastABTestParams{Subject: "Or this?", SamplePercent: 40}},
		`{"subject":"Hi","ab_test":null}`:                                     {Subject: String("Hi"), RemoveABTest: true},
		`{"ab_test":{"from":"b@acme.com","more_versions":[{"subject":"C"}]}}`: {ABTest: &BroadcastABTestParams{From: "b@acme.com", MoreVersions: []ABVersion{{Subject: "C"}}}},
		`{"translations":[{"language":"id","subject":"Halo"}]}`:               {Translations: &[]ContentTranslation{{Language: "id", Subject: "Halo"}}},
		`{"translations":[]}`: {Translations: &[]ContentTranslation{}},
	} {
		if got, err := json.Marshal(&p); err != nil || string(got) != want {
			t.Errorf("got %s %v, want %s", got, err, want)
		}
	}
}
