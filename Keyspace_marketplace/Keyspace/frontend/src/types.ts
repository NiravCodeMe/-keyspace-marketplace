export type ProductBase = {
    id: number;
    title: string;
    platform: string;
    region: string;
    description: string;
    art: string;
    retail_cents: number;
    popularity: number;
};
export type Product = ProductBase & {
    price_cents: number;
    offer_count: number;
};
export type Offer = {
    id: number;
    price_cents: number;
    stock: number;
    seller: string;
    rating: string;
};
export type Detail = ProductBase & {
    offers: Offer[];
};
export type Block = {
    id: number;
    kind: string;
    title: string;
    subtitle: string;
    button: string;
    eyebrow: string;
    products?: Product[];
    benefits?: {
        id: number;
        label: string;
        icon: string;
    }[];
};
export type User = {
    id: number;
    email: string;
};
export type CartItem = {
    offerId: number;
    productId: number;
    title: string;
    art: string;
    platform: string;
    region: string;
    seller: string;
    price_cents: number;
};
export type Order = {
    id: number;
    total_cents: number;
    created_at: number;
    items: {
        title: string;
        seller: string;
        price_cents: number;
        digital_key: string;
    }[];
};
export type Filters = {
    q: string;
    platform: string;
    region: string;
    sort: string;
    min: string;
    max: string;
    available: string;
};
export type QuoteItem = (CartItem & {
    stock: number;
    available: true;
}) | {
    offerId: number;
    available: false;
};
export type Quote = {
    items: QuoteItem[];
    total_cents: number;
};
