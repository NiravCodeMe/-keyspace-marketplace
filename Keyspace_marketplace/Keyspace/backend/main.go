package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

//go:embed schema.sql seed.sql
var migrations embed.FS

const sessionAge = 7 * 24 * time.Hour
const iterations = 600000

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{16,100}$`)

type authWindow struct {
	count int
	until time.Time
}

// Accessed under the database mutex. Bound memory, and never trust user-supplied forwarding headers.
func (a *App) allowAuth(r *http.Request, now time.Time) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if a.authLimits == nil {
		a.authLimits = make(map[string]authWindow)
	}
	for key, entry := range a.authLimits {
		if !now.Before(entry.until) {
			delete(a.authLimits, key)
		}
	}
	entry, ok := a.authLimits[host]
	if !ok {
		if len(a.authLimits) >= 4096 {
			return false
		}
		entry = authWindow{until: now.Add(time.Minute)}
	}
	if entry.count >= 20 {
		return false
	}
	entry.count++
	a.authLimits[host] = entry
	return true
}

type App struct {
	db         *DB
	secure     bool
	static     string
	authLimits map[string]authWindow
}
type apiError struct {
	status  int
	message string
}

func (e apiError) Error() string { return e.message }
func bad(s string) error         { return apiError{400, s} }
func fail(s int, m string) error { return apiError{s, m} }
func must[T any](v T, e error) T {
	if e != nil {
		panic(e)
	}
	return v
}
func (a *App) q(q string, args ...any) []Row { return must(a.db.query(q, args...)) }
func randomHex(n int) string {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func digest(s string) string { v := sha256.Sum256([]byte(s)); return hex.EncodeToString(v[:]) }

// PBKDF2-HMAC-SHA256, one 32-byte block, salted and versioned by iteration count.
func derive(password string, salt []byte, n int) []byte {
	h := hmac.New(sha256.New, []byte(password))
	h.Write(salt)
	h.Write([]byte{0, 0, 0, 1})
	u := h.Sum(nil)
	t := append([]byte(nil), u...)
	for i := 1; i < n; i++ {
		h.Reset()
		h.Write(u)
		u = h.Sum(u[:0])
		for j := range t {
			t[j] ^= u[j]
		}
	}
	return t
}
func hashPassword(p string) string {
	salt := must(hex.DecodeString(randomHex(16)))
	return fmt.Sprintf("%d$%x$%x", iterations, salt, derive(p, salt, iterations))
}

var dummyPasswordHash = fmt.Sprintf("%d$%032x$%064x", iterations, 0, 0)

func verify(p, stored string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 3 {
		return false
	}
	n, e := strconv.Atoi(parts[0])
	salt, e2 := hex.DecodeString(parts[1])
	want, e3 := hex.DecodeString(parts[2])
	if e != nil || e2 != nil || e3 != nil || n < 1 || n > 1000000 {
		return false
	}
	return subtle.ConstantTimeCompare(want, derive(p, salt, n)) == 1
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return fail(415, "JSON required")
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32768)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return bad("Invalid JSON body")
	}
	if e := d.Decode(new(any)); e != io.EOF {
		return bad("Unexpected trailing JSON")
	}
	return nil
}
func (a *App) user(r *http.Request) Row {
	c, e := r.Cookie("market_session")
	if e != nil {
		return nil
	}
	rows := a.q("SELECT u.id,u.email FROM users u JOIN sessions s ON s.user_id=u.id WHERE s.token_hash=? AND s.expires_at>?", digest(c.Value), time.Now().Unix())
	if len(rows) == 0 {
		return nil
	}
	return rows[0]
}
func (a *App) cookie(w http.ResponseWriter, token string, age int) {
	http.SetCookie(w, &http.Cookie{Name: "market_session", Value: token, Path: "/", HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteStrictMode, MaxAge: age})
}
func (a *App) session(w http.ResponseWriter, id int64) {
	token := randomHex(32)
	a.q("DELETE FROM sessions WHERE expires_at<=?", time.Now().Unix())
	a.q("INSERT INTO sessions VALUES(?,?,?)", digest(token), id, time.Now().Add(sessionAge).Unix())
	a.cookie(w, token, int(sessionAge.Seconds()))
}

func (a *App) route(w http.ResponseWriter, r *http.Request) (any, error) {
	path := strings.TrimPrefix(r.URL.Path, "/api/")
	u := a.user(r)
	switch {
	case r.Method == "GET" && path == "health":
		return map[string]any{"status": "ok"}, nil
	case r.Method == "GET" && path == "home":
		blocks := a.q("SELECT * FROM homepage_blocks ORDER BY position")
		for _, b := range blocks {
			switch b["kind"] {
			case "benefits":
				b["benefits"] = a.q("SELECT * FROM homepage_benefits ORDER BY id")
			case "hero":
				b["products"] = a.q(productSQL + " HAVING COUNT(o.id)>0 ORDER BY p.popularity DESC LIMIT 3")
			case "bestsellers":
				b["products"] = a.q(productSQL + " HAVING COUNT(o.id)>0 ORDER BY p.popularity DESC LIMIT 4")
			case "deals":
				b["products"] = a.q(productSQL + " HAVING COUNT(o.id)>0 ORDER BY price_cents ASC LIMIT 4")
			}
		}
		return blocks, nil
	case r.Method == "GET" && path == "products":
		return a.products(r)
	case r.Method == "GET" && strings.HasPrefix(path, "products/"):
		id, e := strconv.Atoi(strings.TrimPrefix(path, "products/"))
		if e != nil || id < 1 {
			return nil, fail(404, "Product not found")
		}
		rows := a.q("SELECT * FROM products WHERE id=?", id)
		if len(rows) == 0 {
			return nil, fail(404, "Product not found")
		}
		p := rows[0]
		p["offers"] = a.q("SELECT o.id,o.price_cents,o.stock,s.name AS seller,s.rating FROM offers o JOIN sellers s ON s.id=o.seller_id WHERE o.product_id=? AND o.stock>0 ORDER BY o.price_cents", id)
		return p, nil
	case r.Method == "GET" && path == "me":
		return map[string]any{"user": u}, nil
	case r.Method == "POST" && (path == "register" || path == "login"):
		if !a.allowAuth(r, time.Now()) {
			w.Header().Set("Retry-After", "60")
			return nil, fail(429, "Too many attempts. Try again in a minute.")
		}
		var in struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if e := decode(w, r, &in); e != nil {
			return nil, e
		}
		email := strings.ToLower(strings.TrimSpace(in.Email))
		address, e := mail.ParseAddress(email)
		if e != nil || address.Address != email || len(email) > 254 || len(in.Password) > 128 || len(in.Password) < 8 {
			return nil, bad("Use a valid email and a password of 8–128 characters")
		}
		rows := a.q("SELECT id,email,password_hash FROM users WHERE email=?", email)
		var id int64
		if path == "register" {
			if len(rows) > 0 {
				return nil, fail(409, "Account already exists")
			}
			a.q("INSERT INTO users(email,password_hash,created_at) VALUES(?,?,?)", email, hashPassword(in.Password), time.Now().Unix())
			id = a.db.lastID()
		} else {
			// Match the password-hashing cost even for a missing account.
			stored := dummyPasswordHash
			if len(rows) > 0 {
				stored = rows[0]["password_hash"].(string)
			}
			if !verify(in.Password, stored) || len(rows) == 0 {
				return nil, fail(401, "Invalid email or password")
			}
			id = rows[0]["id"].(int64)
		}
		if c, e := r.Cookie("market_session"); e == nil {
			a.q("DELETE FROM sessions WHERE token_hash=?", digest(c.Value))
		}
		a.session(w, id)
		return map[string]any{"user": Row{"id": id, "email": email}}, nil
	case r.Method == "POST" && path == "logout":
		if c, e := r.Cookie("market_session"); e == nil {
			a.q("DELETE FROM sessions WHERE token_hash=?", digest(c.Value))
		}
		a.cookie(w, "", -1)
		return Row{"ok": true}, nil
	case r.Method == "POST" && path == "cart/quote":
		return a.quote(w, r)
	case r.Method == "POST" && path == "checkout":
		return a.checkout(w, r, u)
	case r.Method == "GET" && path == "orders":
		if u == nil {
			return nil, fail(401, "Sign in to see orders")
		}
		rows := a.q("SELECT id FROM orders WHERE user_id=? ORDER BY id DESC", u["id"])
		out := []Row{}
		for _, row := range rows {
			out = append(out, a.order(row["id"].(int64), u["id"].(int64)))
		}
		return out, nil
	case r.Method == "GET" && strings.HasPrefix(path, "orders/"):
		if u == nil {
			return nil, fail(401, "Sign in to see orders")
		}
		id, e := strconv.ParseInt(strings.TrimPrefix(path, "orders/"), 10, 64)
		if e != nil {
			return nil, fail(404, "Order not found")
		}
		o := a.order(id, u["id"].(int64))
		if o == nil {
			return nil, fail(404, "Order not found")
		}
		return o, nil
	}
	return nil, fail(404, "Endpoint not found")
}
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	// The Vite development server handles its own HTML; production assets need no inline scripts.
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
	if a.secure {
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		if r.Method != "GET" {
			if origin := r.Header.Get("Origin"); origin != "" {
				o, e := url.Parse(origin)
				if e != nil || (o.Scheme != "http" && o.Scheme != "https") || !strings.EqualFold(o.Host, r.Host) {
					write(w, 403, Row{"error": "Cross-origin request rejected"})
					return
				}
			}
			if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				write(w, 403, Row{"error": "Cross-site request rejected"})
				return
			}
		}
		a.db.mu.Lock()
		defer a.db.mu.Unlock()
		defer func() {
			if e := recover(); e != nil {
				log.Printf("API error: %v", e)
				write(w, 500, Row{"error": "Internal server error"})
			}
		}()
		v, e := a.route(w, r)
		if e != nil {
			var ae apiError
			if errors.As(e, &ae) {
				write(w, ae.status, Row{"error": ae.message})
			} else {
				log.Print(e)
				write(w, 500, Row{"error": "Internal server error"})
			}
			return
		}
		write(w, 200, v)
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		http.Error(w, "Method not allowed", 405)
		return
	}
	if strings.Contains(r.URL.Path, "..") {
		http.NotFound(w, r)
		return
	}
	p := filepath.Join(a.static, strings.TrimPrefix(r.URL.Path, "/"))
	if strings.HasPrefix(r.URL.Path, "/assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	if info, e := os.Stat(p); e == nil && !info.IsDir() {
		http.ServeFile(w, r, p)
		return
	}
	if filepath.Ext(r.URL.Path) != "" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, filepath.Join(a.static, "index.html"))
}
func main() {
	db := must(openDB(env("DB_PATH", "market.db")))
	defer db.close()
	for _, f := range []string{"schema.sql", "seed.sql"} {
		if e := db.script(string(must(migrations.ReadFile(f)))); e != nil {
			log.Fatal(e)
		}
	}
	a := &App{db: db, secure: os.Getenv("SECURE_COOKIE") == "true", static: env("STATIC_DIR", "../frontend/dist")}
	server := &http.Server{Addr: ":" + env("PORT", "8080"), Handler: a, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Marketplace listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
