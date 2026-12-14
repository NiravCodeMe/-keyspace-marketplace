package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestSearch(t *testing.T) {
	for _, q := range []string{"neon", "front", "neom", "noen", "neon frntier", "NEON FRONTIER"} {
		if relevance("Neon Frontier", q) == 0 {
			t.Errorf("no match for %q", q)
		}
	}
	if relevance("Neon Frontier", "banana") != 0 {
		t.Fatal("unrelated result")
	}
}
func TestPBKDF2(t *testing.T) {
	if got := hex.EncodeToString(derive("password", []byte("salt"), 2)); got != "ae4d0c95af6b46d32d0adff928f06dd02a303f8ef3c251dfd6e2d85a95474c43" {
		t.Fatal(got)
	}
}
func TestMarketplace(t *testing.T) {
	db, e := openDB(filepath.Join(t.TempDir(), "test.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.close()
	for _, name := range []string{"schema.sql", "seed.sql"} {
		b, _ := migrations.ReadFile(name)
		if e = db.script(string(b)); e != nil {
			t.Fatal(e)
		}
	}
	a := &App{db: db}
	call := func(method, path string, body any, cookie *http.Cookie, want int) *httptest.ResponseRecorder {
		var b []byte
		if body != nil {
			b, _ = json.Marshal(body)
		}
		r := httptest.NewRequest(method, "http://example.test/api/"+path, bytes.NewReader(b))
		r.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s got %d want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		return w
	}
	call("GET", "home", nil, nil, 200)
	w := call("GET", "products?q=neom&platform=Steam", nil, nil, 200)
	var products []Row
	json.Unmarshal(w.Body.Bytes(), &products)
	if len(products) != 1 || products[0]["title"] != "Neon Frontier" {
		t.Fatal(products)
	}
	call("GET", "products?min=2000&max=1000", nil, nil, 400)
	call("GET", "products/999", nil, nil, 404)
	cross := httptest.NewRequest("POST", "http://example.test/api/logout", nil)
	cross.Header.Set("Origin", "https://untrusted.example")
	cw := httptest.NewRecorder()
	a.ServeHTTP(cw, cross)
	if cw.Code != 403 {
		t.Fatal("cross-origin POST was accepted")
	}
	call("GET", "orders", nil, nil, 401)
	call("POST", "checkout", Row{}, nil, 401)
	creds := Row{"email": "first@example.test", "password": "test-password-123"}
	c := call("POST", "register", creds, nil, 200).Result().Cookies()[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
		t.Fatal("cookie flags")
	}
	call("POST", "register", creds, nil, 409)
	call("POST", "login", Row{"email": "first@example.test", "password": "incorrect"}, nil, 401)
	call("POST", "login", creds, nil, 200)
	call("GET", "me", nil, c, 200)
	price := a.q("SELECT price_cents FROM offers WHERE id=11")[0]["price_cents"].(int64)
	stock := a.q("SELECT stock FROM offers WHERE id=11")[0]["stock"].(int64)
	req := Row{"requestId": "request-id-1234567", "offerIds": []int{11}, "expectedTotal": price}
	badReq := Row{"requestId": "request-id-7654321", "offerIds": []int{11}, "expectedTotal": price - 1}
	call("POST", "checkout", badReq, c, 409)
	call("POST", "checkout", Row{"requestId": "request-id-7654322", "offerIds": []int{11, 99999}, "expectedTotal": price}, c, 409)
	if a.q("SELECT stock FROM offers WHERE id=11")[0]["stock"] != stock {
		t.Fatal("stock not rolled back")
	}
	first := call("POST", "checkout", req, c, 200)
	second := call("POST", "checkout", req, c, 200)
	call("POST", "checkout", Row{"requestId": req["requestId"], "offerIds": []int{12}, "expectedTotal": price}, c, 409)
	call("POST", "checkout", Row{"requestId": req["requestId"], "offerIds": []int{11}, "expectedTotal": price + 1}, c, 409)
	if first.Body.String() != second.Body.String() {
		t.Fatal("idempotency failed")
	}
	if a.q("SELECT stock FROM offers WHERE id=11")[0]["stock"] != stock-1 {
		t.Fatal("incorrect stock")
	}
	var order Row
	json.Unmarshal(first.Body.Bytes(), &order)
	items := order["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["digital_key"] == nil {
		t.Fatal(order)
	}
	call("GET", "orders/1", nil, c, 200)
	call("GET", "orders", nil, c, 200)
	c2 := call("POST", "register", Row{"email": "second@example.test", "password": "test-password-123"}, nil, 200).Result().Cookies()[0]
	call("GET", "orders/1", nil, c2, 404)
	call("POST", "logout", Row{}, c, 200)
	call("GET", "orders", nil, c, 401)
	a.q("UPDATE offers SET stock=0 WHERE product_id=1")
	w = call("GET", "products?q=neon", nil, nil, 200)
	json.Unmarshal(w.Body.Bytes(), &products)
	if len(products) != 1 || products[0]["offer_count"] != float64(0) {
		t.Fatal("sold-out product missing", products)
	}
}
