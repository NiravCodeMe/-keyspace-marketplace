package main

import (
	"net/http"
	"strings"
	"time"
)

func (a *App) order(id, user int64) Row {
	rows := a.q("SELECT id,total_cents,created_at FROM orders WHERE id=? AND user_id=?", id, user)
	if len(rows) == 0 {
		return nil
	}
	o := rows[0]
	o["items"] = a.q("SELECT title,seller,price_cents,digital_key FROM order_items WHERE order_id=? ORDER BY id", id)
	return o
}
func (a *App) checkout(w http.ResponseWriter, r *http.Request, u Row) (any, error) {
	if u == nil {
		return nil, fail(401, "Sign in to checkout")
	}
	var in struct {
		RequestID     string `json:"requestId"`
		OfferIDs      []int  `json:"offerIds"`
		ExpectedTotal int    `json:"expectedTotal"`
	}
	if e := decode(w, r, &in); e != nil {
		return nil, e
	}
	if !requestIDPattern.MatchString(in.RequestID) || len(in.OfferIDs) < 1 || len(in.OfferIDs) > 20 || in.ExpectedTotal < 1 {
		return nil, bad("Invalid checkout request")
	}
	uid := u["id"].(int64)
	if e := a.db.script("BEGIN IMMEDIATE"); e != nil {
		return nil, e
	}
	committed := false
	defer func() {
		if !committed {
			a.db.script("ROLLBACK")
		}
	}()
	if old := a.q("SELECT id FROM orders WHERE user_id=? AND request_id=?", uid, in.RequestID); len(old) > 0 {
		id := old[0]["id"].(int64)
		previous := a.order(id, uid)
		stored := a.q("SELECT offer_id FROM order_items WHERE order_id=? ORDER BY id", id)
		if previous["total_cents"].(int64) != int64(in.ExpectedTotal) || len(stored) != len(in.OfferIDs) {
			return nil, fail(409, "Request ID was already used for a different cart")
		}
		for i, item := range stored {
			if item["offer_id"].(int64) != int64(in.OfferIDs[i]) {
				return nil, fail(409, "Request ID was already used for a different cart")
			}
		}
		return previous, nil
	}
	items := []Row{}
	total := int64(0)
	for _, id := range in.OfferIDs {
		rows := a.q(`SELECT o.id,o.price_cents,o.stock,p.title,s.name AS seller FROM offers o JOIN products p ON p.id=o.product_id JOIN sellers s ON s.id=o.seller_id WHERE o.id=?`, id)
		if len(rows) == 0 || rows[0]["stock"].(int64) < 1 {
			return nil, fail(409, "An offer is no longer available")
		}
		item := rows[0]
		a.q("UPDATE offers SET stock=stock-1 WHERE id=? AND stock>0", id)
		if a.db.changes() != 1 {
			return nil, fail(409, "Offer sold out")
		}
		total += item["price_cents"].(int64)
		items = append(items, item)
	}
	if total != int64(in.ExpectedTotal) {
		return nil, fail(409, "Prices changed. Refresh your cart before paying.")
	}
	a.q("INSERT INTO orders(user_id,request_id,total_cents,created_at) VALUES(?,?,?,?)", uid, in.RequestID, total, time.Now().Unix())
	id := a.db.lastID()
	for _, item := range items {
		a.q("INSERT INTO order_items(order_id,offer_id,title,seller,price_cents,digital_key) VALUES(?,?,?,?,?,?)", id, item["id"], item["title"], item["seller"], item["price_cents"], "DEMO-"+strings.ToUpper(randomHex(12)))
	}
	if e := a.db.script("COMMIT"); e != nil {
		return nil, e
	}
	committed = true
	return a.order(id, uid), nil
}
