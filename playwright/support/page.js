const { expect } = require('@playwright/test');
const { compileCatalog } = require('../scripts/catalog');
const catalog = compileCatalog();

function element(page, id, fields = {}) {
  const locator = catalog.elements[id];
  if (!locator) throw new Error('Unknown catalog element: ' + id);
  const template = locator.name ?? locator.label ?? locator.text;
  const name = template?.replace(/\{(\w+)\}/g, (_, key) => {
    if (!Object.hasOwn(fields, key)) throw new Error('Missing locator parameter ' + key);
    return fields[key];
  });
  if (locator.role) return page.getByRole(locator.role, { name, exact: true });
  if (locator.label) return page.getByLabel(name, { exact: true });
  if (locator.text) return page.getByText(name, { exact: true });
  return page.locator(locator.css);
}

async function openHome(page, baseURL, { backend, campaigns }) {
  const api = catalog.app.localApiOrigin;
  const pathFor = id => catalog.endpoints[id].path;
  await page.route('**/*', async route => {
    const request = route.request();
    const url = new URL(request.url());
    if (url.origin === baseURL) return route.continue();
    if (url.origin !== api) return route.abort('blockedbyclient');
    const cors = { 'access-control-allow-origin': baseURL };
    if (backend) {
      // Preserve the method, multipart body and Range header for the real Go handler.
      const response = await route.fetch({ url: backend.origin + url.pathname + url.search, maxRedirects: 0 });
      try { await route.fulfill({ response, headers: { ...response.headers(), ...cors } }); }
      finally { await response.dispose(); }
      return;
    }
    if (request.method() === 'GET' && url.pathname === pathFor('campaignList')) {
      return route.fulfill({ contentType: 'application/json', body: JSON.stringify(campaigns), headers: cors });
    }
    if (request.method() === 'GET' && url.pathname === pathFor('csvProbe')) {
      return route.fulfill({ json: 'Skipped', headers: cors });
    }
    return route.abort('blockedbyclient');
  });
  await Promise.all([
    page.waitForResponse(response => response.url() === api + pathFor('campaignList') && response.ok()),
    page.goto('/'),
  ]);
  await expect(element(page, 'home.heading')).toBeVisible();
}

module.exports = { catalog, element, openHome };
