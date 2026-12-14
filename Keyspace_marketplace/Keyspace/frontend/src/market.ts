import type { CartItem } from './types';
export const money = (c: number) => new Intl.NumberFormat('en-IE', { style: 'currency', currency: 'EUR' }).format(c / 100);
export const art = (p: {
    art: string;
}) => `/art/${encodeURIComponent(p.art)}.svg`;
export const makeId = () => Array.from(crypto.getRandomValues(new Uint8Array(16)), b => b.toString(16).padStart(2, '0')).join('');
const cartKey = 'keyspace-cart-v2';
const validItem = (x: unknown): x is CartItem => {
    if (!x || typeof x !== 'object')
        return false;
    const i = x as Partial<CartItem>;
    return Number.isSafeInteger(i.offerId) && i.offerId! > 0 && Number.isSafeInteger(i.productId) && i.productId! > 0 && Number.isSafeInteger(i.price_cents) && i.price_cents! > 0 && i.price_cents! <= 10000000 && [i.title, i.art, i.platform, i.region, i.seller].every(v => typeof v === 'string' && v.length < 250);
};
// One localStorage record keeps the cart and its idempotency key together. Legacy
// records from version 1 are read once; invalid display snapshots are discarded.
export function loadCart(): {
    items: CartItem[];
    requestId: string;
} {
    try {
        const saved = JSON.parse(localStorage.getItem(cartKey) || 'null');
        const raw = saved?.items ?? JSON.parse(localStorage.getItem('keyspace-cart') || '[]');
        const requestId = saved?.requestId ?? localStorage.getItem('keyspace-request');
        const items = Array.isArray(raw) ? raw.filter(validItem).slice(0, 20) : [];
        return { items, requestId: typeof requestId === 'string' && /^[A-Za-z0-9_-]{16,100}$/.test(requestId) && items.length === raw?.length ? requestId : makeId() };
    }
    catch {
        return { items: [], requestId: makeId() };
    }
}
export function persistCart(items: CartItem[], requestId: string) {
    try {
        localStorage.setItem(cartKey, JSON.stringify({ items, requestId }));
        localStorage.removeItem('keyspace-cart');
        localStorage.removeItem('keyspace-request');
    }
    catch { /* in-memory cart still works */ }
}
export class ApiError extends Error {
    constructor(public status: number, message: string) { super(message); this.name = 'ApiError'; }
}
export async function api<T>(path: string, body?: unknown): Promise<T> {
    let response: Response;
    try {
        response = await fetch('/api/' + path, { credentials: 'same-origin', signal: AbortSignal.timeout(25000), ...(body === undefined ? {} : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }) });
    }
    catch {
        throw new ApiError(0, 'The server is taking too long or is unavailable. Try again.');
    }
    const result = await response.json().catch(() => null);
    if (!response.ok)
        throw new ApiError(response.status, result?.error || `Request failed (${response.status}). Try again.`);
    if (result === null)
        throw new ApiError(response.status, 'Unexpected response from the server. Try again.');
    return result as T;
}
