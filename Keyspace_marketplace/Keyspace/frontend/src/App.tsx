import React from 'react';
import type { Product, Offer, Detail, Block, User, CartItem, Order, Filters, Quote } from './types';
import { api, ApiError, money, art, makeId, loadCart, persistCart } from './market';
import { Icon } from './components';
import { HomePage, StorePage, ProductPage } from './catalog-pages';
type State = {
    route: string;
    search: string;
    filters: Filters;
    home: Block[];
    products: Product[];
    detail: Detail | null;
    user: User | null;
    cart: CartItem[];
    orders: Order[];
    order: Order | null;
    loading: boolean;
    authReady: boolean;
    busy: boolean;
    error: string;
    notice: string;
    email: string;
    password: string;
    authMode: 'login' | 'register';
    requestId: string;
};
const initialFilters: Filters = { q: '', platform: '', region: '', sort: 'relevance', min: '', max: '', available: '' };
const initialCart = loadCart();
export class App extends React.Component<Record<string, never>, State> {
    state: State = { route: '/', search: '', filters: initialFilters, home: [], products: [], detail: null, user: null, cart: initialCart.items, orders: [], order: null, loading: true, authReady: false, busy: false, error: '', notice: '', email: '', password: '', authMode: 'login', requestId: initialCart.requestId };
    private sequence = 0;
    private pending = false;
    private authReturn = '/cart';
    private returnTo = (path: string) => /^\/(?:checkout|cart|orders|order\/\d+|product\/\d+|store)?(?:\?[^#]*)?$/.test(path) ? path : '/';
    componentDidMount() { window.addEventListener('hashchange', this.navigate); this.navigate(); api<{
        user: User | null;
    }>('me').then(({ user }) => this.setState({ user, authReady: true }, () => { if (this.state.route === '/orders' || this.state.route.startsWith('/order/'))
        this.navigate(); })).catch(() => this.setState({ authReady: true })); }
    componentWillUnmount() { window.removeEventListener('hashchange', this.navigate); }
    navigate = async () => { const hash = location.hash.slice(1) || '/'; const [route, query = ''] = hash.split('?'); const params = new URLSearchParams(query); const filters: Filters = { q: params.get('q') || '', platform: params.get('platform') || '', region: params.get('region') || '', sort: params.get('sort') || 'relevance', min: params.get('min') || '', max: params.get('max') || '', available: params.get('available') || '' }; if (route === '/login')
        this.authReturn = this.returnTo(params.get('next') || '/'); const seq = ++this.sequence; this.setState({ route, filters, search: filters.q, loading: true, error: '', detail: null, order: null, notice: '' }); window.scrollTo(0, 0); try {
        let update: Partial<State> = {};
        if (route === '/')
            update = { home: await api<Block[]>('home') };
        else if (route === '/store')
            update = { products: await api<Product[]>('products?' + params.toString()) };
        else if (route.startsWith('/product/'))
            update = { detail: await api<Detail>('products/' + route.split('/')[2]) };
        else if (route === '/orders' && this.state.user)
            update = { orders: await api<Order[]>('orders') };
        else if (route.startsWith('/order/') && this.state.user)
            update = { order: await api<Order>('orders/' + route.split('/')[2]) };
        if (seq === this.sequence)
            this.setState({ ...update, loading: false } as Pick<State, keyof State>);
    }
    catch (e) {
        if (seq === this.sequence)
            this.setState({ loading: false, error: (e as Error).message });
    } };
    go = (route: string) => { if (location.hash === '#' + route)
        this.navigate();
    else
        location.hash = route; };
    setFilters = (patch: Partial<Filters>) => { const f = { ...this.state.filters, ...patch }; const p = new URLSearchParams(); Object.entries(f).forEach(([k, v]) => { if (v && !(k === 'sort' && v === 'relevance'))
        p.set(k, v); }); this.go('/store' + (p.size ? '?' + p.toString() : '')); };
    search = (e: React.FormEvent) => { e.preventDefault(); const q = this.state.search.trim(); this.go('/store' + (q ? '?q=' + encodeURIComponent(q) : '')); };
    saveCart = (cart: CartItem[], preserveRequest = false) => { const requestId = preserveRequest ? this.state.requestId : makeId(); persistCart(cart, requestId); this.setState({ cart, requestId }); };
    changeCart = (cart: CartItem[]) => { if (!this.pending)
        this.saveCart(cart); };
    add = (p: Detail, o: Offer, go = false) => { if (this.pending)
        return; if (this.state.cart.filter(x => x.offerId === o.id).length >= o.stock) {
        this.setState({ notice: "You already have all available units of this offer in your cart." });
        return;
    } if (this.state.cart.length >= 20) {
        this.setState({ notice: 'Cart limit reached (20 items).' });
        return;
    } const item: CartItem = { offerId: o.id, productId: p.id, title: p.title, art: p.art, platform: p.platform, region: p.region, seller: o.seller, price_cents: o.price_cents }; this.saveCart([...this.state.cart, item]); if (go)
        this.go('/cart');
    else
        this.setState({ notice: 'Added to your cart.' }); };
    auth = async (e: React.FormEvent) => { e.preventDefault(); if (this.pending)
        return; this.pending = true; const next = this.authReturn; this.setState({ busy: true, error: '' }); try {
        const { user } = await api<{
            user: User;
        }>(this.state.authMode, { email: this.state.email, password: this.state.password });
        this.setState({ user, password: '', busy: false }, () => this.go(next));
    }
    catch (e) {
        this.setState({ error: (e as Error).message, busy: false });
    }
    finally {
        this.pending = false;
    } };
    login = (back = '/') => { this.authReturn = this.returnTo(back); this.setState({ authMode: 'login', error: '' }); this.go('/login?next=' + encodeURIComponent(this.authReturn)); };
    logout = async () => { if (this.pending)
        return; this.pending = true; try {
        await api('logout', {});
        this.setState({ user: null, orders: [], order: null });
        this.go('/');
    }
    catch (e) {
        this.setState({ error: (e as Error).message });
    }
    finally {
        this.pending = false;
    } };
    pay = async () => { if (this.pending || !this.state.cart.length)
        return; this.pending = true; this.setState({ busy: true, error: '' }); try {
        const o = await api<Order>('checkout', { requestId: this.state.requestId, offerIds: this.state.cart.map(x => x.offerId), expectedTotal: this.total() });
        this.saveCart([]);
        this.setState({ busy: false });
        this.go('/order/' + o.id);
    }
    catch (e) {
        this.setState({ error: (e as Error).message, busy: false });
        if (e instanceof ApiError && e.status === 401) {
            this.setState({ user: null });
            this.login('/checkout');
        }
    }
    finally {
        this.pending = false;
    } };
    total = () => this.state.cart.reduce((n, x) => n + x.price_cents, 0);
    refreshCart = async () => { if (this.pending || !this.state.cart.length)
        return; this.pending = true; this.setState({ busy: true, error: '' }); try {
        const before = this.state.cart;
        const quote = await api<Quote>('cart/quote', { offerIds: before.map(x => x.offerId) });
        const checked: CartItem[] = quote.items.flatMap(x => x.available ? [{ offerId: x.offerId, productId: x.productId, title: x.title, art: x.art, platform: x.platform, region: x.region, seller: x.seller, price_cents: x.price_cents }] : []);
        const unchanged = checked.length === before.length && checked.every((x, i) => x.offerId === before[i].offerId && x.price_cents === before[i].price_cents);
        this.saveCart(checked, unchanged);
        const removed = before.length - checked.length;
        this.setState({ busy: false, notice: removed ? `${removed} unavailable item(s) removed. Review your updated cart.` : unchanged ? 'Prices and availability are up to date.' : 'Prices updated. Review your cart before payment.' });
    }
    catch (e) {
        this.setState({ busy: false, error: (e as Error).message });
    }
    finally {
        this.pending = false;
    } };
    header() { const s = this.state; return <header className="header"><div className="shell topbar"><a className="brand" href="#/" aria-label="Keyspace home"><span className="brandmark">K</span><span>keyspace<small>MARKETPLACE</small></span></a><form className="search" onSubmit={this.search}><Icon name="search"/><input aria-label="Search games" placeholder="Search games, even with typos" maxLength={100} value={s.search} onChange={e => this.setState({ search: e.target.value })}/><button type="submit" aria-label="Submit search">Search</button></form><div className="top-actions"><span className="locale"><Icon name="globe"/> EN · EUR</span><a className="cart-link" href="#/cart" aria-label={`Cart, ${s.cart.length} items`}><Icon name="cart"/><span className="counter">{s.cart.length}</span></a>{s.user ? <a href="#/orders" className="account"><Icon name="user"/><span>My orders</span></a> : <button className="account" onClick={() => this.login(location.hash.slice(1) || s.route)}><Icon name="user"/><span>Log in</span></button>}</div></div><nav className="shell nav"><a href="#/store" className="nav-all">☰ &nbsp; All categories</a><a href="#/store?sort=price-asc">Cheap games</a>{['Steam', 'Xbox', 'PlayStation', 'Nintendo'].map(x => <a key={x} href={'#/store?platform=' + x}>{x}</a>)}<a href="#/store?sort=popular">Top games</a></nav></header>; }
    cart() { const s = this.state; if (!s.cart.length)
        return <div className="empty panel"><div className="empty-icon"><Icon name="cart"/></div><h1>Your cart is empty</h1><p>Find your next adventure in the store.</p><a className="button yellow" href="#/store">Browse games</a></div>; return <><h1>Your shopping cart</h1><div className="checkout-layout"><div>{s.cart.map((x, i) => <div className="panel cart-item" key={i}><img src={art(x)} alt=""/><div><h3><a href={'#/product/' + x.productId}>{x.title}</a></h3><p>{x.platform} · {x.region}</p><p>Seller: {x.seller}</p></div><strong>{money(x.price_cents)}</strong><button className="icon-button" aria-label={'Remove ' + x.title} disabled={s.busy} onClick={() => this.changeCart(s.cart.filter((_, j) => i !== j))}><Icon name="close"/></button></div>)}<button className="button outline" disabled={s.busy} onClick={this.refreshCart}>Refresh cart prices</button></div><aside className="panel summary"><h2>Order summary</h2><p>{s.cart.length} digital {s.cart.length === 1 ? 'key' : 'keys'}</p><div className="total"><span>Total</span><strong>{money(this.total())}</strong></div><button className="button yellow wide" disabled={s.busy || !s.authReady} onClick={() => s.user ? this.go('/checkout') : this.login('/checkout')}>Continue to checkout <Icon name="arrow"/></button><p className="muted">Demo checkout. No real money is charged. Prices and stock are validated by the server.</p></aside></div></>; }
    checkout() { const s = this.state; if (!s.authReady)
        return <p>Checking session…</p>; if (!s.user)
        return <div className="panel empty"><h1>Sign in to checkout</h1><button className="button yellow" onClick={() => this.login('/checkout')}>Log in</button></div>; if (!s.cart.length)
        return <div className="panel empty"><h1>Cart is empty</h1><a href="#/store" className="button yellow">Browse games</a></div>; return <><div className="breadcrumb"><a href="#/cart">Cart</a> / Checkout</div><h1>Checkout</h1><div className="checkout-layout"><div className="panel checkout"><h2>1. Your account</h2><p>{s.user.email}</p><h2>2. Payment method</h2><div className="payment"><span className="dot"/><div><strong>Simulated payment</strong><p>No card details. No real transaction.</p></div></div><h2>3. Instant digital delivery</h2><p>Your demo keys will appear in your order history after payment.</p></div><aside className="panel summary"><h2>Order summary</h2>{s.cart.map((x, i) => <div className="line" key={i}><span>{x.title}</span><strong>{money(x.price_cents)}</strong></div>)}<div className="total"><span>Total</span><strong>{money(this.total())}</strong></div><button className="button yellow wide" disabled={s.busy} onClick={this.pay}>{s.busy ? 'Processing…' : 'Pay ' + money(this.total()) + ' (demo)'}</button><a href="#/cart">Back to cart</a><p className="muted">If payment is interrupted, retry without changing your cart. The same request cannot create a duplicate order.</p></aside></div></>; }
    authPage() { const s = this.state; return <div className="auth panel"><span className="eyebrow">WELCOME TO KEYSPACE</span><h1>{s.authMode === 'login' ? 'Log in' : 'Create your account'}</h1><p>{s.authMode === 'login' ? 'Access your orders and complete purchases.' : 'Start exploring the digital marketplace.'}</p><form onSubmit={this.auth}><label>Email<input type="email" autoComplete="email" required maxLength={254} value={s.email} onChange={e => this.setState({ email: e.target.value })}/></label><label>Password<input type="password" autoComplete={s.authMode === 'login' ? 'current-password' : 'new-password'} minLength={8} maxLength={128} required value={s.password} onChange={e => this.setState({ password: e.target.value })}/></label><button className="button yellow wide" disabled={s.busy}>{s.busy ? 'Please wait…' : s.authMode === 'login' ? 'Log in' : 'Create account'}</button></form><button className="text-button" disabled={s.busy} onClick={() => this.setState({ authMode: s.authMode === 'login' ? 'register' : 'login', error: '' })}>{s.authMode === 'login' ? 'New here? Create an account' : 'Already have an account? Log in'}</button><small>Use a demo email and a unique password. Not affiliated with Eneba.</small></div>; }
    orders() { const s = this.state; if (!s.authReady)
        return <p>Checking session…</p>; if (!s.user)
        return <div className="empty panel"><h1>Sign in to view orders</h1><button className="button yellow" onClick={() => this.login(s.route)}>Log in</button></div>; if (s.route === '/orders')
        return <><div className="section-heading"><div><h1>My orders</h1><p>{s.user.email}</p></div><button className="button outline" onClick={this.logout}>Log out</button></div>{s.orders.length ? s.orders.map(o => <a className="panel order-list" key={o.id} href={'#/order/' + o.id}><div><strong>Order #{o.id}</strong><p>{new Date(o.created_at * 1000).toLocaleDateString()} · {o.items.length} keys</p></div><strong>{money(o.total_cents)} <span className="positive">✓</span></strong></a>) : <div className="panel empty"><h2>No orders yet</h2><a href="#/store" className="button yellow">Explore games</a></div>}</>; const o = s.order; if (!o)
        return null; return <div className="receipt panel"><div className="success-icon">✓</div><h1>Order #{o.id} complete</h1><p>Simulated payment successful. Your demo keys are ready.</p>{o.items.map((item, i) => <div className="key-box" key={i}><h3>{item.title}</h3><p>{item.seller} · {money(item.price_cents)}</p><code>{item.digital_key}</code><button className="button outline" onClick={async () => { try {
        await navigator.clipboard.writeText(item.digital_key);
        this.setState({ notice: 'Key copied.' });
    }
    catch {
        this.setState({ notice: 'Select the key to copy it manually.' });
    } }}>Copy key</button><small>Demo key — cannot activate a real game.</small></div>)}<div className="total"><span>Paid (simulated)</span><strong>{money(o.total_cents)}</strong></div><a className="button yellow" href="#/orders">My order history</a></div>; }
    render() { const s = this.state; let page: React.ReactNode; if (s.loading)
        page = <div className="loading" role="status"><span className="spinner" aria-hidden="true"/>Loading marketplace…</div>;
    else if (s.error && s.route !== '/login' && s.route !== '/checkout' && s.route !== '/cart')
        page = <div className="panel empty"><h2>Something went wrong</h2><p>{s.error}</p><button className="button yellow" onClick={this.navigate}>Try again</button></div>;
    else if (s.route === '/')
        page = <HomePage blocks={s.home}/>;
    else if (s.route === '/store')
        page = <StorePage filters={s.filters} products={s.products} setFilters={this.setFilters} go={this.go}/>;
    else if (s.route.startsWith('/product/'))
        page = s.detail ? <ProductPage product={s.detail} add={this.add}/> : null;
    else if (s.route === '/cart')
        page = this.cart();
    else if (s.route === '/checkout')
        page = this.checkout();
    else if (s.route === '/login')
        page = this.authPage();
    else if (s.route === '/orders' || s.route.startsWith('/order/'))
        page = this.orders();
    else
        page = <div className="panel empty"><h1>Page not found</h1><a href="#/">Return home</a></div>; return <><a className="skip-link" href="#main-content" onClick={e => { e.preventDefault(); document.getElementById("main-content")?.focus(); }}>Skip to content</a>{this.header()}<main id="main-content" tabIndex={-1} className="shell main">{s.error && ['/login', '/checkout', '/cart'].includes(s.route) && <div className="alert" role="alert">{s.error}</div>}{s.notice && <div className="notice" role="status">{s.notice}<button className="icon-button" onClick={() => this.setState({ notice: '' })} aria-label="Dismiss message"><Icon name="close"/></button></div>}{page}</main><footer><div className="shell footer"><div><strong>keyspace.</strong><p>Independent Eneba internship demo · fictional games and sellers.</p></div><div>No real payments or game keys.<br /><a href="#/store">Browse marketplace</a> · <a href="#/orders">My orders</a></div></div></footer></>; }
}
