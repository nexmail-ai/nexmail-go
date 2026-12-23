# nexmail for Go

Generated from the [nexmail API](https://api.nexmail.ai/public/docs).

```sh
go get github.com/nexmail-ai/nexmail-go
```

```go
import (
	nexmail "github.com/nexmail-ai/nexmail-go"
	"github.com/nexmail-ai/nexmail-go/client"
)

nx := client.NewClient() // reads NEXMAIL_API_KEY

sent, err := nx.Messages.Send(ctx, &nexmail.SendMessagesRequest{
	ClientID:       "your-brand-id",
	IdempotencyKey: nexmail.String("receipt-1042"),
	Body: &nexmail.SendMessage{
		To:    &nexmail.SendMessageTo{MessageTo: &nexmail.MessageTo{Email: nexmail.String("ana@example.com")}},
		Email: &nexmail.MessageEmail{Subject: nexmail.String("Your receipt"), HTML: nexmail.String("<p>Thank you!</p>")},
	},
})
```

Lists return one page. Ask for the next with `Offset` while `HasMore` is true.

## Webhooks

A delivery is refused when it is more than five minutes old. The same one can arrive twice, so skip an `id` you have seen.

```go
// An error means nexmail did not send it. Pass the body as it arrived, not parsed.
event, err := nexmail.VerifyWebhook(body, r.Header.Get("NexMail-Signature"), os.Getenv("NEXMAIL_WEBHOOK_SECRET"))
```

## Retries

Reads are retried twice on a timeout, 408, 429 or 5xx. **POSTs are never retried for you**, so a
message cannot go out twice. To repeat one safely, send the same idempotency key again.
