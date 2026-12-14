package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func testApp(t *testing.T) *App {
	t.Helper()
	db, err := openDB(filepath.Join(t.TempDir(), "market.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.close)
	for _, name := range []string{"schema.sql", "seed.sql"} {
		data, _ := migrations.ReadFile(name)
		if err = db.script(string(data)); err != nil {
			t.Fatal(err)
		}
	}
	return &App{db: db}
}
func request(a *App, method, path string, body any, cookie *http.Cookie) *httptest.ResponseRecorder {
	data, _ := json.Marshal(body)
	r := httptest.NewRequest(method, "http://example.test/api/"+path, bytes.NewReader(data))
	r.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}
func TestQuoteAndAvailability(t *testing.T) {
	a := testApp(t)
	a.q("UPDATE offers SET stock=1 WHERE id=11")
	price := a.q("SELECT price_cents FROM offers WHERE id=11")[0]["price_cents"].(int64)
	w := request(a, "POST", "cart/quote", Row{"offerIds": []int{11, 11, 99999}}, nil)
	var quote struct {
		Items []struct {
			OfferID   int   `json:"offerId"`
			Available bool  `json:"available"`
			Price     int64 `json:"price_cents"`
		}
		Total int64 `json:"total_cents"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &quote) != nil || len(quote.Items) != 3 {
		t.Fatal(w.Code, w.Body.String())
	}
	if !quote.Items[0].Available || quote.Items[1].Available || quote.Items[2].Available || quote.Total != price || quote.Items[0].OfferID != 11 {
		t.Fatal(quote)
	}
	if a.q("SELECT stock FROM offers WHERE id=11")[0]["stock"] != int64(1) {
		t.Fatal("quote modified stock")
	}
	if request(a, "POST", "cart/quote", Row{"offerIds": []int{-1}}, nil).Code != 400 {
		t.Fatal("invalid offer accepted")
	}
	a.q("UPDATE offers SET stock=0 WHERE product_id=1")
	w = request(a, "GET", "products?q=neon&available=true", nil, nil)
	if w.Code != 200 || w.Body.String() != "[]\n" {
		t.Fatal(w.Body.String())
	}
	w = request(a, "GET", "products?sort=price-asc", nil, nil)
	var products []Row
	json.Unmarshal(w.Body.Bytes(), &products)
	if len(products) != 12 || products[len(products)-1]["id"] != float64(1) {
		t.Fatal("sold-out product should sort last")
	}
	w = request(a, "GET", "products?min=1000&max=1500&available=true", nil, nil)
	json.Unmarshal(w.Body.Bytes(), &products)
	if len(products) == 0 {
		t.Fatal("expected matches")
	}
	for _, p := range products {
		price := p["price_cents"].(float64)
		if price < 1000 || price > 1500 {
			t.Fatal(p)
		}
	}
}
func TestConcurrentCheckout(t *testing.T) {
	a := testApp(t)
	a.q("UPDATE offers SET stock=1 WHERE id=11")
	price := a.q("SELECT price_cents FROM offers WHERE id=11")[0]["price_cents"].(int64)
	c := request(a, "POST", "register", Row{"email": "race@example.test", "password": "race-demo-password"}, nil).Result().Cookies()[0]
	var wg sync.WaitGroup
	results := make(chan int, 2)
	for _, id := range []string{"concurrent-order-a", "concurrent-order-b"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- request(a, "POST", "checkout", Row{"requestId": id, "offerIds": []int{11}, "expectedTotal": price}, c).Code
		}()
	}
	wg.Wait()
	close(results)
	counts := map[int]int{}
	for code := range results {
		counts[code]++
	}
	if counts[200] != 1 || counts[409] != 1 {
		t.Fatal(counts)
	}
	if a.q("SELECT COUNT(*) AS n FROM orders")[0]["n"] != int64(1) || a.q("SELECT stock FROM offers WHERE id=11")[0]["stock"] != int64(0) {
		t.Fatal("concurrent inventory inconsistent")
	}
}
func TestAuthThrottleAndHeaders(t *testing.T) {
	a := testApp(t)
	now := time.Now()
	r := httptest.NewRequest("POST", "http://example.test/api/login", nil)
	for i := 0; i < 20; i++ {
		if !a.allowAuth(r, now) {
			t.Fatal("premature limit")
		}
	}
	if a.allowAuth(r, now) {
		t.Fatal("limit exceeded")
	}
	if !a.allowAuth(r, now.Add(time.Minute)) {
		t.Fatal("limit did not reset")
	}
	a.secure = true
	w := request(a, "GET", "health", nil, nil)
	if w.Header().Get("Content-Security-Policy") == "" || w.Header().Get("Strict-Transport-Security") == "" {
		t.Fatal("missing security headers")
	}
	r.Header.Set("Content-Type", "application/jsonx")
	var payload Row
	if decode(httptest.NewRecorder(), r, &payload) == nil {
		t.Fatal("wrong media type accepted")
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", "https://other.example")
	w = httptest.NewRecorder()
	a.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	// The actual HTTP route returns 429 without executing another password hash.
	a.authLimits = nil
	for i := 0; i < 20; i++ {
		a.allowAuth(r, time.Now())
	}
	r.Header.Del("Origin")
	w = httptest.NewRecorder()
	a.ServeHTTP(w, r)
	if w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatal(w.Code)
	}
}
