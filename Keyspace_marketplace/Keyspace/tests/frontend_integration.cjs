/* React controller + live Go HTTP API integration. This is intentionally NOT a browser
 * test: lifecycle events, CSS/layout and real browser cookies are covered by browser_smoke.py.
 * Requires Node 22, installed frontend npm dependencies, and a fresh running demo server. */
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { createRequire } = require('node:module');
const { randomUUID } = require('node:crypto');
const frontend = path.resolve(__dirname, '../frontend');
const fromFrontend = createRequire(path.join(frontend, 'package.json'));
const ts = fromFrontend('typescript');
const { renderToStaticMarkup } = fromFrontend('react-dom/server');
const build = fs.mkdtempSync(path.join(frontend, '.test-build-'));
const base = process.env.MARKETPLACE_URL || 'http://localhost:8080';
const memory = new Map();
const realFetch = global.fetch;
let cookie = '';
let dropPaymentResponse = false;
let checks = 0;
function check(condition, label) { assert.ok(condition, label); checks++; console.log('PASS', label); }
Object.defineProperty(global, 'localStorage', { configurable: true, value: {
  getItem: key => memory.get(key) ?? null,
  setItem: (key, value) => memory.set(key, String(value)),
  removeItem: key => memory.delete(key)
}});
let hashValue = '#/';
global.location = { get hash() { return hashValue; }, set hash(value) { hashValue = value.startsWith('#') ? value : '#' + value; } };
global.window = { scrollTo() {} };
global.fetch = async (target, options = {}) => {
  const headers = new Headers(options.headers);
  if (cookie) headers.set('Cookie', cookie);
  const response = await realFetch(new URL(target, base), { ...options, headers });
  const setCookie = response.headers.get('set-cookie');
  if (setCookie) cookie = setCookie.split(';')[0];
  if (dropPaymentResponse && target === '/api/checkout' && response.ok) {
    dropPaymentResponse = false;
    await response.arrayBuffer();
    throw new Error('simulated dropped payment response');
  }
  return response;
};
async function main() {
  fs.writeFileSync(path.join(build, 'package.json'), '{"type":"commonjs"}');
  for (const file of fs.readdirSync(path.join(frontend, 'src'))) {
    if (!/\.tsx?$/.test(file)) continue;
    const source = fs.readFileSync(path.join(frontend, 'src', file), 'utf8');
    const result = ts.transpileModule(source, { fileName: file, compilerOptions: {
      target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS, jsx: ts.JsxEmit.ReactJSX, esModuleInterop: true
    }});
    fs.writeFileSync(path.join(build, file.replace(/\.tsx?$/, '.js')), result.outputText);
  }
  const { App } = require(path.join(build, 'App.js'));
  const { loadCart, api } = require(path.join(build, 'market.js'));
  const app = new App({});
  // Synchronous state adapter; no claim that React scheduling or DOM was exercised.
  app.setState = (patch, callback) => {
    const next = typeof patch === 'function' ? patch(app.state, {}) : patch;
    app.state = { ...app.state, ...next }; if (callback) callback();
  };
  app.state.authReady = true;
  const render = () => renderToStaticMarkup(app.render());
  const navigate = async hash => { location.hash = '#' + hash; await app.navigate(); };
  await navigate('/');
  check(app.state.home.length === 4 && render().includes('Your next adventure starts here'), 'database-driven homepage renders');
  await navigate('/store?q=noen&platform=Steam&available=true');
  check(app.state.products.length === 1 && app.state.products[0].title === 'Neon Frontier' && render().includes('Neon Frontier'), 'transposed typo plus platform and stock filter');
  await navigate('/store?q=unfindable');
  check(render().includes('No games found'), 'empty search result renders');
  await navigate('/product/1');
  const product = app.state.detail;
  check(product.offers.length === 3 && render().includes('Compare 3 seller offers'), 'product detail and seller list render');
  app.add(product, product.offers[0]);
  app.add(product, product.offers[1]);
  await navigate('/cart');
  check(app.state.cart.length === 2 && render().includes('Your shopping cart'), 'cart accepts distinct sellers');
  const saved = loadCart();
  check(saved.items.length === 2 && saved.requestId === app.state.requestId, 'cart and request ID persist together');
  await app.refreshCart();
  check(app.state.requestId === saved.requestId && app.state.cart.length === 2, 'unchanged quote preserves idempotency key');
  app.changeCart([app.state.cart[0]]);
  check(app.state.requestId !== saved.requestId && app.state.cart.length === 1, 'cart mutation rotates idempotency key');
  app.login('/checkout');
  await app.navigate();
  check(app.state.route === '/login' && location.hash.includes('next=%2Fcheckout') && render().includes('<h1>Log in</h1>'), 'login route retains return path');
  app.setState({ authMode:'register', email:`integration-${randomUUID()}@example.test`, password:'demo-test-password-2027' });
  await app.auth({ preventDefault() {} });
  await app.navigate();
  check(app.state.user && app.state.route === '/checkout' && render().includes('Simulated payment'), 'registration restores checkout');
  const id = app.state.requestId;
  dropPaymentResponse = true;
  await app.pay();
  check(app.state.cart.length === 1 && app.state.requestId === id && app.state.error, 'lost payment response preserves cart and request ID');
  await app.pay();
  await app.navigate();
  check(app.state.cart.length === 0 && app.state.order.items[0].digital_key.startsWith('DEMO-') && render().includes('complete'), 'safe retry returns order and demo key');
  await navigate('/orders');
  check(app.state.orders.length === 1 && render().includes('My orders'), 'only one order after retry');
  await app.logout();
  await navigate('/orders');
  check(app.state.user === null && render().includes('Sign in to view orders'), 'logout hides order history');
  await assert.rejects(api('orders'), error => error.status === 401);
  check(true, 'server also rejects unauthenticated order requests');
  console.log(`Frontend controller/live API integration: ${checks} checks passed.`);
}
main().catch(error => { console.error(error); process.exitCode = 1; }).finally(() => fs.rmSync(build, { recursive:true, force:true }));
