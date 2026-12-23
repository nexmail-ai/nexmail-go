package nexmail_test

import ("context"; "encoding/json"; "errors"; "net/http"; "os"; "strings"; "testing"
	nexmail "github.com/nexmail-ai/nexmail-go"; "github.com/nexmail-ai/nexmail-go/client"; "github.com/nexmail-ai/nexmail-go/core"; "github.com/nexmail-ai/nexmail-go/option")

func TestAgainstMock(t *testing.T) {
	base, ctx := os.Getenv("MOCK"), context.Background()
	nx := client.NewClient(option.WithAPIKey("nxm_test"), option.WithBaseURL(base), option.WithHTTPHeader(http.Header{"X-Run": {"go"}}))
	ids, n := map[string]bool{}, 0
	for {
		page, err := nx.Brands.List(ctx, &nexmail.ListBrandsRequest{Limit: nexmail.Int(50), Offset: nexmail.Int(n)})
		if err != nil { t.Fatal(err) }
		for _, b := range page.Data { ids[b.ID] = true; n++ }
		if !page.HasMore { break }
	}
	if n != 120 || len(ids) != 120 { t.Fatal(n, len(ids)) }
	msg := &nexmail.SendMessage{To: &nexmail.SendMessageTo{MessageTo: &nexmail.MessageTo{Email: nexmail.String("a@example.com")}}, Email: &nexmail.MessageEmail{Subject: nexmail.String("Hi"), Text: nexmail.String("Hello")}}
	r, err := nx.Messages.Send(ctx, &nexmail.SendMessagesRequest{ClientID: "ok", IdempotencyKey: nexmail.String("k1"), Body: msg})
	if err != nil || r.Data.ID != "s1" { t.Fatal(r, err) }
	status := func(err error) int { var e *core.APIError; if errors.As(err, &e) { return e.StatusCode }; return 0 }
	_, err = nx.Messages.Send(ctx, &nexmail.SendMessagesRequest{ClientID: "down", Body: msg})
	if status(err) != 503 { t.Fatal(err) }
	b, err := nx.Brands.Get(ctx, &nexmail.GetBrandsRequest{ClientID: "flaky"})
	if err != nil || b.Data.ID != "b0" { t.Fatal(b, err) }
	_, err = nx.Brands.Get(ctx, &nexmail.GetBrandsRequest{ClientID: "none"})
	if status(err) != 404 { t.Fatal(err) }
	res, err := http.Get(base + "/_log?run=go"); if err != nil { t.Fatal(err) }
	var log []struct{ Path, Key, Body string }; json.NewDecoder(res.Body).Decode(&log)
	down, flaky := 0, 0
	for _, l := range log {
		if strings.HasSuffix(l.Path, "/down/messages") { down++ }
		if strings.HasSuffix(l.Path, "/flaky") { flaky++ }
		if strings.HasSuffix(l.Path, "/ok/messages") && (l.Key != "k1" || l.Body != `{"to":{"email":"a@example.com"},"email":{"subject":"Hi","text":"Hello"}}`) { t.Fatal(l) }
	}
	_, err = nx.Users.Get(ctx, &nexmail.GetUsersRequest{ClientID: "ok", UserID: "a/b ?c"})
	res, _ = http.Get(base + "/_log?run=go"); log = nil; json.NewDecoder(res.Body).Decode(&log)
	if status(err) != 404 || !strings.HasSuffix(log[len(log)-1].Path, "/ok/users/a%2Fb%20%3Fc") { t.Fatal(err, log[len(log)-1]) }
	var w struct{ Body, Good, Old string }; res, _ = http.Get(base + "/_webhook"); json.NewDecoder(res.Body).Decode(&w)
	if e, err := nexmail.VerifyWebhook([]byte(w.Body), w.Good, "whsec_test"); err != nil || e.Data["to"] != "Zoë ☕" { t.Fatal(e, err) }
	for _, c := range [][3]string{{w.Body + " ", w.Good, "whsec_test"}, {w.Body, w.Old, "whsec_test"}, {w.Body, w.Good, "whsec_no"}, {w.Body, "", "whsec_test"}, {w.Body, w.Good, ""}} {
		if _, err := nexmail.VerifyWebhook([]byte(c[0]), c[1], c[2]); err == nil { t.Fatal("accepted a bad webhook", c) }
	}
	_, err = client.NewClient(option.WithAPIKey("nxm_invalid")).Brands.List(ctx, &nexmail.ListBrandsRequest{}) // the real API
	if status(err) != 401 { t.Fatal(err) }
	if down != 1 || flaky != 2 { t.Fatal(down, flaky) }
}
