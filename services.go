package iletops

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

type EmailsService struct{ c *Client }

// SendOptions, gönderim ayarları.
type SendOptions struct {
	// IdempotencyKey: aynı anahtarla tekrarlanan istek ikinci e-posta oluşturmaz. Boşsa SDK üretir;
	// böylece yeniden denemeler çift gönderime yol açmaz.
	IdempotencyKey string
}

// Send, e-posta gönderir. opts nil olabilir.
func (s *EmailsService) Send(ctx context.Context, req *SendEmailRequest, opts *SendOptions) (*SendEmailResponse, error) {
	key := ""
	if opts != nil {
		key = opts.IdempotencyKey
	}
	if key == "" {
		key = newUUID()
	}
	var out SendEmailResponse
	err := s.c.Do(ctx, "POST", "/emails", req, &out, &RequestOptions{Headers: map[string]string{"Idempotency-Key": key}})
	return &out, err
}

// SendBatch, en fazla 100 e-posta gönderir. Ya hepsi kabul edilir ya hiçbiri. Toplu gönderimde ek kullanılamaz.
func (s *EmailsService) SendBatch(ctx context.Context, reqs []SendEmailRequest) ([]SendEmailResponse, error) {
	var out struct {
		Data []SendEmailResponse `json:"data"`
	}
	err := s.c.Do(ctx, "POST", "/emails/batch", reqs, &out, nil)
	return out.Data, err
}

func (s *EmailsService) Get(ctx context.Context, id string) (*Email, error) {
	var out Email
	err := s.c.Do(ctx, "GET", "/emails/"+pathID(id), nil, &out, nil)
	return &out, err
}

func (s *EmailsService) List(ctx context.Context, p *ListEmailsParams) (*EmailList, error) {
	q := url.Values{}
	if p != nil {
		if p.Limit > 0 {
			q.Set("limit", strconv.Itoa(p.Limit))
		}
		for k, v := range map[string]string{"after": p.After, "status": p.Status, "domain_id": p.DomainID, "q": p.Query} {
			if v != "" {
				q.Set(k, v)
			}
		}
	}
	var out EmailList
	err := s.c.Do(ctx, "GET", "/emails", nil, &out, &RequestOptions{Query: q})
	return &out, err
}

// Cancel, henüz gönderilmemiş planlı e-postayı iptal eder.
func (s *EmailsService) Cancel(ctx context.Context, id string) error {
	return s.c.Do(ctx, "POST", "/emails/"+pathID(id)+"/cancel", nil, nil, &RequestOptions{Idempotent: ptr(true)})
}

func (s *EmailsService) Reschedule(ctx context.Context, id string, at time.Time) error {
	return s.c.Do(ctx, "PATCH", "/emails/"+pathID(id), map[string]any{"scheduled_at": at}, nil, nil)
}

type DomainsService struct{ c *Client }

// Create alan adını Türkiye bölgesine ekler.
func (s *DomainsService) Create(ctx context.Context, name string) (*Domain, error) {
	return s.create(ctx, map[string]string{"name": name})
}

// CreateInRegion alan adını verilen gönderim bölgesine ekler. Bölge sonradan değiştirilemez.
func (s *DomainsService) CreateInRegion(ctx context.Context, name string, region Region) (*Domain, error) {
	return s.create(ctx, map[string]string{"name": name, "region": string(region)})
}

func (s *DomainsService) create(ctx context.Context, body map[string]string) (*Domain, error) {
	var out Domain
	err := s.c.Do(ctx, "POST", "/domains", body, &out, nil)
	return &out, err
}

func (s *DomainsService) List(ctx context.Context) ([]Domain, error) {
	var out struct {
		Data []Domain `json:"data"`
	}
	err := s.c.Do(ctx, "GET", "/domains", nil, &out, nil)
	return out.Data, err
}

func (s *DomainsService) Get(ctx context.Context, id string) (*Domain, error) {
	var out Domain
	err := s.c.Do(ctx, "GET", "/domains/"+pathID(id), nil, &out, nil)
	return &out, err
}

// Update, açılma ve tıklama takibini değiştirir; bundan sonra gönderilen e-postalara uygulanır.
func (s *DomainsService) Update(ctx context.Context, id string, req *UpdateDomainRequest) (*Domain, error) {
	var out Domain
	err := s.c.Do(ctx, "PATCH", "/domains/"+pathID(id), req, &out, nil)
	return &out, err
}

// Verify, DNS kayıtlarını şimdi kontrol eder.
func (s *DomainsService) Verify(ctx context.Context, id string) (*Domain, error) {
	var out Domain
	err := s.c.Do(ctx, "POST", "/domains/"+pathID(id)+"/verify", nil, &out, &RequestOptions{Idempotent: ptr(true)})
	return &out, err
}

// Health, DMARC, SPF ve son 30 günün geri dönüş ve şikâyet oranlarından sağlık raporu.
func (s *DomainsService) Health(ctx context.Context, id string) (*DomainHealth, error) {
	var out DomainHealth
	err := s.c.Do(ctx, "GET", "/domains/"+pathID(id)+"/health", nil, &out, nil)
	return &out, err
}

func (s *DomainsService) Remove(ctx context.Context, id string) error {
	return s.c.Do(ctx, "DELETE", "/domains/"+pathID(id), nil, nil, nil)
}

type TemplatesService struct{ c *Client }

func (s *TemplatesService) List(ctx context.Context) ([]Template, error) {
	var out struct {
		Data []Template `json:"data"`
	}
	err := s.c.Do(ctx, "GET", "/templates", nil, &out, nil)
	return out.Data, err
}

// Get, şablonu kimlik ya da alias ile getirir.
func (s *TemplatesService) Get(ctx context.Context, idOrAlias string) (*Template, error) {
	var out Template
	err := s.c.Do(ctx, "GET", "/templates/"+pathID(idOrAlias), nil, &out, nil)
	return &out, err
}

func (s *TemplatesService) Create(ctx context.Context, req *TemplateRequest) (*Template, error) {
	var out Template
	err := s.c.Do(ctx, "POST", "/templates", req, &out, nil)
	return &out, err
}

func (s *TemplatesService) Update(ctx context.Context, idOrAlias string, req *TemplateRequest) (*Template, error) {
	var out Template
	err := s.c.Do(ctx, "PATCH", "/templates/"+pathID(idOrAlias), req, &out, nil)
	return &out, err
}

func (s *TemplatesService) Remove(ctx context.Context, idOrAlias string) error {
	return s.c.Do(ctx, "DELETE", "/templates/"+pathID(idOrAlias), nil, nil, nil)
}

// Publish, taslağı yeni sürüm olarak yayımlar; gönderimler bundan sonra bu sürümü kullanır.
func (s *TemplatesService) Publish(ctx context.Context, idOrAlias string) error {
	return s.c.Do(ctx, "POST", "/templates/"+pathID(idOrAlias)+"/publish", nil, nil, nil)
}

// Render, şablonu değişkenlerle doldurup sonucu döner; hiçbir şey gönderilmez. version 0 ise taslak işlenir.
func (s *TemplatesService) Render(ctx context.Context, idOrAlias string, variables map[string]any, version int) (*RenderedTemplate, error) {
	body := map[string]any{"variables": variables}
	if variables == nil {
		body["variables"] = map[string]any{}
	}
	if version > 0 {
		body["version"] = version
	}
	var out RenderedTemplate
	err := s.c.Do(ctx, "POST", "/templates/"+pathID(idOrAlias)+"/render", body, &out, &RequestOptions{Idempotent: ptr(true)})
	return &out, err
}

type SuppressionsService struct{ c *Client }

func (s *SuppressionsService) List(ctx context.Context, email string, limit int) ([]Suppression, error) {
	q := url.Values{}
	if email != "" {
		q.Set("email", email)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var out struct {
		Data []Suppression `json:"data"`
	}
	err := s.c.Do(ctx, "GET", "/suppressions", nil, &out, &RequestOptions{Query: q})
	return out.Data, err
}

func (s *SuppressionsService) Add(ctx context.Context, email string) (*Suppression, error) {
	var out Suppression
	err := s.c.Do(ctx, "POST", "/suppressions", map[string]string{"email": email}, &out, nil)
	return &out, err
}

func (s *SuppressionsService) Remove(ctx context.Context, id string) error {
	return s.c.Do(ctx, "DELETE", "/suppressions/"+pathID(id), nil, nil, nil)
}

type WebhooksService struct{ c *Client }

// Create, webhook uç noktası ekler. Dönen Secret yalnızca bu yanıtta gelir; saklayın.
func (s *WebhooksService) Create(ctx context.Context, endpoint string, events []string) (*Webhook, error) {
	var out Webhook
	err := s.c.Do(ctx, "POST", "/webhooks", map[string]any{"url": endpoint, "events": events}, &out, nil)
	return &out, err
}

func (s *WebhooksService) List(ctx context.Context) ([]Webhook, error) {
	var out struct {
		Data []Webhook `json:"data"`
	}
	err := s.c.Do(ctx, "GET", "/webhooks", nil, &out, nil)
	return out.Data, err
}

func (s *WebhooksService) Update(ctx context.Context, id string, req *UpdateWebhookRequest) (*Webhook, error) {
	var out Webhook
	err := s.c.Do(ctx, "PATCH", "/webhooks/"+pathID(id), req, &out, nil)
	return &out, err
}

// RotateSecret, yeni sır üretir; eski sır 24 saat daha geçerli kalır.
func (s *WebhooksService) RotateSecret(ctx context.Context, id string) (string, error) {
	var out struct {
		Secret string `json:"secret"`
	}
	err := s.c.Do(ctx, "POST", "/webhooks/"+pathID(id)+"/rotate-secret", nil, &out, nil)
	return out.Secret, err
}

func (s *WebhooksService) Remove(ctx context.Context, id string) error {
	return s.c.Do(ctx, "DELETE", "/webhooks/"+pathID(id), nil, nil, nil)
}

type DeliverabilityService struct{ c *Client }

// Check, içeriği, gönderilmiş bir e-postayı ya da şablonu denetler. Hiçbir şey gönderilmez.
func (s *DeliverabilityService) Check(ctx context.Context, req *DeliverabilityCheckRequest) (*DeliverabilityCheck, error) {
	var out DeliverabilityCheck
	err := s.c.Do(ctx, "POST", "/deliverability/check", req, &out, &RequestOptions{Idempotent: ptr(true)})
	return &out, err
}
