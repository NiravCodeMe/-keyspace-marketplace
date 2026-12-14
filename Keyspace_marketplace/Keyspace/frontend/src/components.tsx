import React from 'react';
import type { Product } from './types';
import { art, money } from './market';
export function Icon({ name }: {
    name: string;
}) { const shapes: Record<string, React.ReactNode> = { search: <><circle cx="11" cy="11" r="7"/><path d="m16 16 5 5"/></>, cart: <><path d="M2 3h3l3 13h11l3-9H6"/><circle cx="9" cy="21" r="1"/><circle cx="19" cy="21" r="1"/></>, user: <><circle cx="12" cy="7" r="4"/><path d="M4 22v-3a8 8 0 0 1 16 0v3"/></>, globe: <><circle cx="12" cy="12" r="9"/><ellipse cx="12" cy="12" rx="4" ry="9"/><path d="M3 12h18"/></>, shield: <><path d="m12 2 8 3v6c0 5-4 9-8 11-4-2-8-6-8-11V5z"/><path d="m8 12 3 3 5-6"/></>, bolt: <path d="m13 2-9 12h7l-1 8 10-12h-7z"/>, arrow: <path d="M4 12h16m-6-6 6 6-6 6"/>, close: <path d="m5 5 14 14M19 5 5 19"/> }; return <svg aria-hidden="true" width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round">{shapes[name]}</svg>; }
export function ProductCard({ p }: {
    p: Product;
}) { return <a className="product-card" href={'#/product/' + p.id}><div className="cover"><img src={art(p)} alt="" loading="lazy" decoding="async"/><span className="platform">{p.platform}</span>{p.offer_count > 0 && <span className="discount">{p.price_cents < p.retail_cents ? `-${Math.round((1 - p.price_cents / p.retail_cents) * 100)}%` : "KEY"}</span>}</div><div className="card-info"><span className="region">{p.region}</span><h3>{p.title} · Digital key</h3>{p.offer_count > 0 ? <><span className="muted">From</span><div className="price"><s>{money(p.retail_cents)}</s><strong>{money(p.price_cents)}</strong></div><small>{p.offer_count} sellers</small></> : <strong>Out of stock</strong>}</div></a>; }
