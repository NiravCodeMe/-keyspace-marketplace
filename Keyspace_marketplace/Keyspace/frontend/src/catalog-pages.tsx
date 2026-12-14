import React from 'react';
import type { Block, Product, Filters, Detail, Offer } from './types';
import { art, money } from './market';
import { Icon, ProductCard } from './components';

// Content and ordering come from /api/home; these components own only presentation.
export function HomePage({ blocks }: { blocks: Block[] }) {
    return <>{blocks.map(block => {
        switch (block.kind) {
            case 'hero':
                return <section className="hero" key={block.id}>
                    <div className="hero-content">
                        <span className="eyebrow">{block.eyebrow}</span>
                        <h1>{block.title}</h1>
                        <p>{block.subtitle}</p>
                        <a className="button yellow" href="#/store?sort=price-asc">{block.button}<Icon name="arrow"/></a>
                    </div>
                    <div className="hero-art" aria-hidden="true">
                        <div className="planet"/><div className="orbit o1"/><div className="orbit o2"/>
                        {block.products?.slice(0, 3).map((p, i) => <div className={`hero-tile tile${i + 1}`} key={p.id}>
                            <img src={art(p)} alt=""/>
                        </div>)}
                    </div>
                </section>;
            case 'benefits':
                return <div className="benefits" key={block.id}>
                    {block.benefits?.map(x => <div key={x.id}><Icon name={x.icon}/>{x.label}</div>)}
                </div>;
            case 'bestsellers':
            case 'deals':
                return <section className="section" key={block.id}>
                    <div className="section-heading">
                        <div><h2>{block.title}</h2><p>{block.subtitle}</p></div>
                        <a href={'#/store?sort=' + (block.kind === 'deals' ? 'price-asc' : 'popular')}>{block.button}<Icon name="arrow"/></a>
                    </div>
                    <div className="cards">{block.products?.map(p => <ProductCard key={p.id} p={p}/>)}</div>
                </section>;
            default:
                return null;
        }
    })}</>;
}

type StoreProps = {
    filters: Filters;
    products: Product[];
    setFilters: (patch: Partial<Filters>) => void;
    go: (path: string) => void;
};
const priceOptions = [500, 1000, 1500, 2000, 3000, 5000];
export function StorePage({ filters: f, products, setFilters, go }: StoreProps) {
    const active = [f.platform, f.region, f.min, f.max, f.available].filter(Boolean).length;
    return <>
        <div className="breadcrumb"><a href="#/">Home</a> / Store</div>
        <div className="store-title">
            <div>
                <span className="eyebrow">EXPLORE THE MARKETPLACE</span>
                <h1>{f.q ? `Results for “${f.q}”` : 'All games'}</h1>
                <p aria-live="polite">{products.length} {products.length === 1 ? 'product' : 'products'}{active ? ` · ${active} active ${active === 1 ? 'filter' : 'filters'}` : ''}</p>
            </div>
            <label className="sort">Sort by
                <select value={f.sort} onChange={e => setFilters({ sort: e.target.value })}>
                    <option value="relevance">Relevance</option><option value="popular">Popularity</option>
                    <option value="price-asc">Lowest price</option><option value="price-desc">Highest price</option><option value="title">Name A–Z</option>
                </select>
            </label>
        </div>
        <div className="store-layout">
            <aside className="filters panel" aria-label="Product filters">
                <h2>Filters</h2>
                <label>Platform
                    <select value={f.platform} onChange={e => setFilters({ platform: e.target.value })}>
                        <option value="">All platforms</option>{['Steam', 'Xbox', 'PlayStation', 'Nintendo'].map(x => <option key={x}>{x}</option>)}
                    </select>
                </label>
                <label>Region
                    <select value={f.region} onChange={e => setFilters({ region: e.target.value })}>
                        <option value="">All regions</option><option>GLOBAL</option><option>EUROPE</option>
                    </select>
                </label>
                <label>Minimum price
                    <select value={f.min} onChange={e => setFilters({ min: e.target.value, max: f.max && Number(f.max) < Number(e.target.value) ? e.target.value : f.max })}>
                        <option value="">Any price</option>{priceOptions.map(x => <option key={x} value={x}>{money(x)}</option>)}
                    </select>
                </label>
                <label>Maximum price
                    <select value={f.max} onChange={e => setFilters({ max: e.target.value, min: f.min && e.target.value && Number(f.min) > Number(e.target.value) ? e.target.value : f.min })}>
                        <option value="">Any price</option>{priceOptions.map(x => <option key={x} value={x}>{money(x)}</option>)}
                    </select>
                </label>
                <label className="check-filter"><input type="checkbox" checked={f.available === 'true'} onChange={e => setFilters({ available: e.target.checked ? 'true' : '' })}/> In stock only</label>
                <button className="button outline" onClick={() => go('/store')}>Clear filters</button>
            </aside>
            <div>{products.length ? <div className="cards store-cards">{products.map(p => <ProductCard key={p.id} p={p}/>)}</div>
                : <div className="empty panel">
                    <h2>No games found</h2><p>Try a shorter search or remove filters.</p>
                    <button className="button yellow" onClick={() => go('/store')}>Browse all games</button>
                </div>}</div>
        </div>
    </>;
}

export function ProductPage({ product: p, add }: { product: Detail; add: (p: Detail, o: Offer, buy?: boolean) => void }) {
    const best = p.offers[0];
    return <>
        <div className="breadcrumb"><a href="#/">Home</a> / <a href="#/store">Games</a> / {p.title}</div>
        <div className="product-layout">
            <div className="product-image"><img src={art(p)} alt={`${p.title} cover art`}/></div>
            <div>
                <span className="eyebrow">DIGITAL KEY · {p.platform}</span><h1>{p.title}</h1>
                <div className="tags"><span>{p.platform}</span><span>{p.region}</span><span>Digital download</span></div>
                <p className="description">{p.description}</p>
                <div className="panel activation"><Icon name="globe"/>
                    <div><strong>Activation region: {p.region}</strong><p>{p.region === 'GLOBAL' ? 'Demo global key.' : 'Demo European region key.'}</p></div>
                </div>
                <div className="panel featured-offer">{best ? <>
                    <span className="eyebrow">BEST AVAILABLE OFFER</span>
                    <div className="big-price"><s>{money(p.retail_cents)}</s><strong>{money(best.price_cents)}</strong></div>
                    <p>Sold by {best.seller} · {best.rating}% positive</p>
                    <div className="actions">
                        <button className="button yellow" onClick={() => add(p, best, true)}>Buy now <Icon name="arrow"/></button>
                        <button className="button outline" onClick={() => add(p, best)}>Add to cart</button>
                    </div>
                </> : <h2>Currently out of stock</h2>}</div>
            </div>
        </div>
        <section className="section">
            <div className="section-heading"><div><h2>Compare {p.offers.length} seller offers</h2><p>Offers are sorted by lowest price. All sellers and keys are fictional.</p></div></div>
            <div className="offers">{p.offers.map(o => <div className="panel offer" key={o.id}>
                <div><strong>{o.seller}</strong><p className="positive">★ {o.rating}% positive · {o.stock} available</p></div>
                <strong className="offer-price">{money(o.price_cents)}</strong>
                <button className="button yellow" aria-label={`Add to cart from ${o.seller}`} onClick={() => add(p, o)}>Add to cart</button>
            </div>)}</div>
        </section>
    </>;
}
