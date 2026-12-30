package live

// browserScript runs as node -e in the target project. Keep the driver in
// the binary so tests exercise the same bytes and project module resolution.
const browserScript = `'use strict';

// One fresh Chromium context per scenario. The parent validates each v2 step.
// Never interpolate model output into code or return browser errors verbatim.
const fs = require('node:fs/promises');
const path = require('node:path');
const readline = require('node:readline');
const [base, start, dir] = process.argv.slice(1);
const send = value => process.stdout.write(JSON.stringify(value) + '\n');

function playwright() {
  try { return require('@playwright/test'); }
  catch { return require('playwright/test'); }
}

function target(page, t) {
  const options = { exact: !!t.exact };
  if (t.role) {
    if (t.name?.trim()) options.name = t.name;
    return page.getByRole(t.role.trim().toLowerCase(), options);
  }
  if (t.label) return page.getByLabel(t.label, options);
  if (t.placeholder) return page.getByPlaceholder(t.placeholder, options);
  if (t.text) return page.getByText(t.text, options);
  if (t.test_id) return page.getByTestId(t.test_id);
  return null;
}

const escaped = value => value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
function urlTarget(origin, value) {
  const text = origin + value.trim();
  return /[?#]/.test(value) ? text : new RegExp('^' + escaped(text) + '(?:[?#].*)?$');
}

// Match scenario.CompileWithMap, including substring title/text assertions,
// exact role names, and first-match actions on a repeated label.
async function perform(page, expect, origin, step) {
  const s = step;
  if (s.click) return target(page, s.click).first().click();
  if (s.check) return target(page, s.check).first().check();
  if (s.fill && !s.fill.value_env && typeof s.fill.value === 'string') {
    return target(page, s.fill).first().fill(s.fill.value);
  }
  if (s.press) return (target(page, s.press)?.first() ?? page.keyboard).press(s.press.key.trim());
  if (s.select) return target(page, s.select).first().selectOption(s.select.option);
  if (s.wait_url) return page.waitForURL(urlTarget(origin, s.wait_url));
  if (s.expect_url) return expect(page).toHaveURL(urlTarget(origin, s.expect_url));
  if (s.expect_title) return expect(page).toHaveTitle(new RegExp(escaped(s.expect_title)));
  if (s.expect_text) return expect(page.getByText(new RegExp(escaped(s.expect_text))).first()).toBeVisible();
  if (s.expect_role) return expect(target(page, s.expect_role).first()).toBeVisible();
  if (s.expect_count) return expect(target(page, s.expect_count)).toHaveCount(s.expect_count.count);
  throw new Error('unsupported step');
}

// Unlike ariaSnapshot, the Chromium tree keeps editable values separate from
// names. Omit values, URLs, and descendants of editors (including passwords).
async function accessibility(session) {
  const { nodes } = await session.send('Accessibility.getFullAXTree');
  const hidden = new Set();
  const lines = [];
  let length = 0;
  for (const n of nodes) {
    if (hidden.has(n.parentId)) {
      hidden.add(n.nodeId);
      continue;
    }
    if (n.properties?.some(p => p.name === 'editable' && p.value.value)) hidden.add(n.nodeId);
    const role = n.role?.value;
    if (n.ignored || !role || role === 'generic' || role === 'InlineTextBox') continue;
    const name = String(n.name?.value || '').replace(/\s+/g, ' ').slice(0, 160);
    const flags = n.properties?.filter(p => ['checked', 'disabled', 'selected', 'expanded'].includes(p.name))
      .map(p => p.name + '=' + p.value.value) ?? [];
    const line = [role, name, ...flags].filter(Boolean).join(' ');
    lines.push(line);
    length += line.length + 1;
    if (length >= 6000) break;
  }
  return lines.join('\n');
}

async function drive(browser, expect, origin, initial) {
  const context = await browser.newContext({ serviceWorkers: 'block', acceptDownloads: false });
  const local = url => url.origin === origin && !url.username && !url.password;
  // Continuing a route follows redirects without another routing callback.
  // Inspect each Location before handing the response back to Chromium.
  await context.route('**/*', async route => {
    try {
      const req = route.request();
      if (!local(new URL(req.url()))) return await route.abort();
      const response = await route.fetch({ maxRedirects: 0, timeout: 10000 });
      const location = response.headers().location;
      if (location && !local(new URL(location, req.url()))) return await route.abort();
      await route.fulfill({ response });
    } catch {
      await route.abort().catch(() => {});
    }
  });
  await context.routeWebSocket('**/*', socket => socket.close());
  const page = await context.newPage();
  context.on('page', popup => popup.close().catch(() => {}));
  page.setDefaultTimeout(8000);
  const session = await context.newCDPSession(page);
  let consoleErrors = 0, failedRequests = 0, index = 0;
  page.on('console', msg => { if (msg.type() === 'error') consoleErrors++; });
  page.on('pageerror', () => consoleErrors++);
  page.on('response', res => { if (res.status() >= 400) failedRequests++; });
  page.on('requestfailed', () => failedRequests++);

  async function observe() {
    const screenshot = 'step-' + index++ + '.png';
    const bytes = await page.screenshot({
      mask: [page.locator('input,textarea,select,[contenteditable],[role=textbox],iframe')],
    });
    const dom = await accessibility(session);
    const url = new URL(page.url());
    if (!local(url)) throw new Error('navigation outside approved origin');
    // autopus:allow unsafe-write Private temporary directory, exclusive creation of a numbered image.
    await fs.writeFile(path.join(dir, screenshot), bytes, { mode: 0o600, flag: 'wx' });
    send({ path: url.pathname, dom, screenshot, consoleErrors, failedRequests });
  }

  const response = await page.goto(initial.href, { timeout: 15000 });
  if (!response?.ok()) throw new Error('start page unavailable');
  const input = readline.createInterface({ input: process.stdin, crlfDelay: Infinity });
  try {
    // Attach the iterator before the first async capture so piped commands
    // cannot be lost while waiting for the first image.
    const steps = input[Symbol.asyncIterator]();
    await observe();
    for await (const line of steps) {
      try {
        await perform(page, expect, origin, JSON.parse(line));
      } catch (err) {
        if (err.matcherResult && !page.isClosed()) send({ error: 'expectation failed', assertionFailed: true });
        else send({ error: 'browser action failed' });
        break;
      }
      await observe();
    }
  } finally {
    input.close();
  }
}

async function main() {
  const url = new URL(base);
  const initial = new URL(start, url);
  if (!['127.0.0.1', '[::1]', 'localhost'].includes(url.hostname) ||
      !['http:', 'https:'].includes(url.protocol) || url.username || url.password ||
      initial.origin !== url.origin || initial.username || initial.password) throw new Error('invalid origin');
  const { chromium, expect } = playwright();
  const browser = await chromium.launch({ headless: true, timeout: 15000 });
  try {
    await drive(browser, expect, url.origin, initial);
  } finally {
    await browser.close();
  }
}

main().catch(() => {
  send({ error: 'live browser unavailable: check Playwright, Chromium and the local start page' });
  process.exitCode = 1;
});
`
