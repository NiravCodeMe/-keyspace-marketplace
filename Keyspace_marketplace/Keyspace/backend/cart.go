package main

import "net/http"

// A quote is a non-reserving, current snapshot of the requested offers. It preserves
// input order, including duplicates, so the client can identify exactly which line
// is no longer available. Checkout still revalidates everything transactionally.
func (a *App) quote(w http.ResponseWriter, r *http.Request) (any, error) {
	var input struct {
		OfferIDs []int `json:"offerIds"`
	}
	if err := decode(w, r, &input); err != nil {
		return nil, err
	}
	if len(input.OfferIDs) > 20 {
		return nil, bad("Cart limit is 20 items")
	}
	items := []Row{}
	used := map[int]int64{}
	var total int64
	for _, id := range input.OfferIDs {
		if id < 1 {
			return nil, bad("Invalid offer ID")
		}
		rows := a.q(`SELECT o.id AS offerId,p.id AS productId,p.title,p.art,p.platform,p.region,s.name AS seller,o.price_cents,o.stock FROM offers o JOIN products p ON p.id=o.product_id JOIN sellers s ON s.id=o.seller_id WHERE o.id=?`, id)
		if len(rows) == 0 {
			items = append(items, Row{"offerId": id, "available": false})
			continue
		}
		item := rows[0]
		used[id]++
		available := used[id] <= item["stock"].(int64)
		item["available"] = available
		if available {
			total += item["price_cents"].(int64)
		}
		items = append(items, item)
	}
	return Row{"items": items, "total_cents": total}, nil
}
