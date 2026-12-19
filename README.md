# İletops Go istemcisi

Go 1.21+, yalnızca standart kütüphane.

```bash
go get github.com/Makrops/iletops-go
```

```go
import iletops "github.com/Makrops/iletops-go"

client := iletops.NewClient("") // EPOSTA_API_ANAHTARI ortam değişkenini okur

sent, err := client.Emails.Send(ctx, &iletops.SendEmailRequest{
	From:    "Mağaza <siparis@ornek.com.tr>",
	To:      []string{"ayse@ornek.com"},
	Subject: "Siparişiniz alındı",
	HTML:    "<p>Merhaba Ayşe</p>",
}, nil)

var apiErr *iletops.Error
switch {
case errors.Is(err, iletops.ErrPermission):
	// alan adı doğrulanmamış ya da anahtarın yetkisi yok
case errors.As(err, &apiErr):
	log.Printf("%s: %s", apiErr.Code, apiErr.Message)
}
```

Şablonla gönderim: `Template: &iletops.TemplateRef{ID: "siparis-onayi", Variables: map[string]any{"siparis_no": "A-1042"}}`.

## Webhook doğrulama

```go
func handler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	event, err := iletops.VerifyWebhook(os.Getenv("ILETOPS_WEBHOOK_SECRET"), r.Header, body, iletops.VerifyOptions{})
	if err != nil {
		http.Error(w, "geçersiz imza", http.StatusBadRequest)
		return
	}
	_ = event.Type
}
```
