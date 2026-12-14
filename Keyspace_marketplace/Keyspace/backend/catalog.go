package main

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

const productSQL = `SELECT p.*, COALESCE(MIN(o.price_cents),p.retail_cents) AS price_cents, COUNT(o.id) AS offer_count FROM products p LEFT JOIN offers o ON o.product_id=p.id AND o.stock>0 GROUP BY p.id`

func norm(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return ' '
	}, s)
}

// Optimal string alignment distance: insertion, deletion, substitution and adjacent transposition.
func distance(a, b string) int {
	x, y := []rune(a), []rune(b)
	d := make([][]int, len(x)+1)
	for i := range d {
		d[i] = make([]int, len(y)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(x); i++ {
		for j := 1; j <= len(y); j++ {
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && x[i-1] == y[j-2] && x[i-2] == y[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(x)][len(y)]
}
func relevance(title, query string) int {
	t, q := norm(title), strings.TrimSpace(norm(query))
	if q == "" {
		return 1
	}
	if strings.TrimSpace(t) == q {
		return 100
	}
	if strings.Contains(t, q) {
		return 80
	}
	score := 0
	for _, term := range strings.Fields(q) {
		best := 0
		for _, word := range strings.Fields(t) {
			if strings.HasPrefix(word, term) {
				best = max(best, 25)
			} else if len([]rune(term)) >= 3 {
				threshold := 1
				if len([]rune(term)) >= 6 {
					threshold = 2
				}
				if d := distance(term, word); d <= threshold {
					best = max(best, 15-d)
				}
			}
		}
		if best == 0 {
			return 0
		}
		score += best
	}
	return min(score, 70)
}
func number(s string, def int) (int, error) {
	if s == "" {
		return def, nil
	}
	n, e := strconv.Atoi(s)
	if e != nil || n < 0 || n > 10000000 {
		return 0, bad("Invalid numeric filter")
	}
	return n, nil
}
func (a *App) products(r *http.Request) (any, error) {
	q := r.URL.Query()
	if len([]rune(q.Get("q"))) > 100 {
		return nil, bad("Search is too long")
	}
	lo, e := number(q.Get("min"), 0)
	if e != nil {
		return nil, e
	}
	hi, e := number(q.Get("max"), 10000000)
	if e != nil {
		return nil, e
	}
	if lo > hi {
		return nil, bad("Invalid price range")
	}
	available := q.Get("available")
	if available != "" && available != "true" {
		return nil, bad("Invalid availability filter")
	}
	rows := a.q(productSQL)
	out := []Row{}
	for _, p := range rows {
		price := p["price_cents"].(int64)
		if available == "true" && p["offer_count"].(int64) == 0 {
			continue
		}
		if price < int64(lo) || price > int64(hi) || (q.Get("platform") != "" && p["platform"] != q.Get("platform")) || (q.Get("region") != "" && p["region"] != q.Get("region")) {
			continue
		}
		score := relevance(p["title"].(string), q.Get("q"))
		if score > 0 {
			p["score"] = score
			out = append(out, p)
		}
	}
	order := q.Get("sort")
	if order != "" && order != "relevance" && order != "price-asc" && order != "price-desc" && order != "popular" && order != "title" {
		return nil, bad("Unknown sort")
	}
	sort.SliceStable(out, func(i, j int) bool {
		x, y := out[i], out[j]
		if order == "price-asc" || order == "price-desc" {
			xs, ys := x["offer_count"].(int64) > 0, y["offer_count"].(int64) > 0
			if xs != ys {
				return xs
			}
		}
		switch order {
		case "price-asc":
			return x["price_cents"].(int64) < y["price_cents"].(int64)
		case "price-desc":
			return x["price_cents"].(int64) > y["price_cents"].(int64)
		case "title":
			return x["title"].(string) < y["title"].(string)
		case "popular":
			return x["popularity"].(int64) > y["popularity"].(int64)
		default:
			if x["score"] != y["score"] {
				return x["score"].(int) > y["score"].(int)
			}
			return x["popularity"].(int64) > y["popularity"].(int64)
		}
	})
	return out, nil
}
