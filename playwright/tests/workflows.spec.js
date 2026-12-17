const { stat } = require('node:fs/promises');
const { randomUUID } = require('node:crypto');
const { test, expect } = require('../support/backend');
const { catalog, element, openHome } = require('../support/page');

function matchesQuery(url, query) {
  const params = new URL(url).searchParams;
  return params.size === Object.keys(query).length && Object.entries(query).every(([key, value]) => params.get(key) === value);
}

async function waitForApi(page, id, action, query) {
  const { path, method } = catalog.endpoints[id];
  const [response] = await Promise.all([
    page.waitForResponse(r => new URL(r.url()).pathname === path && r.request().method() === method && (!query || matchesQuery(r.url(), query))),
    action(),
  ]);
  expect(response.ok(), `${method} ${path} returned ${response.status()}`).toBe(true);
}

function actionsFor(page, scenario) {
  const el = (id, values) => element(page, id, values);
  const button = id => el(id).click();
  const videos = el('scanner.videos');
  const { args, workflow } = scenario;
  let campaign = workflow === 'campaignLifecycle' ? 'Survey' + randomUUID().slice(0, 8) : catalog.testData.campaigns.sample[0].name;
  const cell = name => el('home.table').getByRole('cell', { name, exact: true });

  return {
    'home.add': async () => {
      await button('home.add');
      await expect(el('home.createTitle')).toBeVisible();
      await expect(el('home.submit')).toBeDisabled();
    },
    'home.name': async () => {
      const { input, expected } = catalog.testData.draft;
      await el('home.name').fill(input);
      await expect(el('home.name')).toHaveValue(expected);
      await expect(el('home.submit')).toBeEnabled();
    },
    'home.cancel': async () => {
      await page.keyboard.press('Escape');
      await expect(el('home.createTitle')).toBeHidden();
      await expect(cell(catalog.testData.draft.expected)).toHaveCount(0);
    },
    'home.create': async () => {
      await el('home.name').fill(campaign);
      await waitForApi(page, 'campaignCreate', () => button('home.submit'));
      await expect(cell(campaign)).toBeVisible();
    },
    'home.select': async () => {
      const select = el('home.select', { campaign });
      await select.check();
      await expect(select).toBeChecked();
    },
    'home.edit': async () => {
      await button('home.edit');
      await expect(el('home.editTitle')).toBeVisible();
      await expect(el('home.name')).toHaveValue(campaign);
    },
    'home.rename': async () => {
      const old = campaign;
      campaign += 'Updated';
      await el('home.name').fill(campaign);
      await waitForApi(page, 'campaignEdit', () => button('home.submit'));
      await page.reload();
      await expect(cell(campaign)).toBeVisible();
      await expect(cell(old)).toHaveCount(0);
    },
    'home.delete': async () => {
      await waitForApi(page, 'campaignDelete', () => button('home.delete'));
      await expect(cell(campaign)).toHaveCount(0);
    },
    'home.list': async () => {
      await button('home.list');
      await expect(el('campaign.heading')).toBeVisible();
    },
    'campaign.scanner': async () => {
      await button('campaign.scanner');
      await expect(el('scanner.heading')).toBeVisible();
    },
    'scanner.configure': async () => {
      await el('scanner.source').selectOption(args.source);
      if (args.source === 'multi') {
        await el('scanner.count').selectOption(String(args.count));
        if (args.value) await el('scanner.type').selectOption(args.value);
      } else if (args.source === 'test_rta') {
        await el('scanner.rta').selectOption(args.value);
      }
      await expect(videos).toHaveCount(args.count);
    },
    'scanner.start': async () => {
      if (args.query) await waitForApi(page, 'stream', () => button('scanner.start'), args.query);
      else await button('scanner.start');
      await expect(el('scanner.stop')).toBeVisible({ timeout: 20_000 });
      await expect.poll(() => videos.evaluateAll(nodes => nodes.filter(v => !v.paused && v.videoWidth > 0).length)).toBe(args.count);
      if (args.query) {
        const sources = await videos.evaluateAll(nodes => nodes.map(v => v.currentSrc));
        for (const [i, url] of sources.entries()) {
          const query = args.source === 'test_rta' && i === 0 ? { type: 's3' } : args.query;
          expect(matchesQuery(url, query), url).toBe(true);
        }
      }
    },
    'scanner.record': async () => {
      await button('scanner.record');
      await expect(el('scanner.stopRecord')).toBeVisible();
      const video = videos.first();
      const initial = await video.evaluate(v => v.getVideoPlaybackQuality().totalVideoFrames);
      await expect.poll(() => video.evaluate(v => v.getVideoPlaybackQuality().totalVideoFrames)).toBeGreaterThan(initial + 2);
    },
    'scanner.stopRecord': async () => {
      const downloads = [];
      const onDownload = download => downloads.push(download);
      page.on('download', onDownload);
      try {
        await button('scanner.stopRecord');
        await expect(page.getByText('Videos Recorded: ' + args.count, { exact: true })).toBeVisible();
        await expect.poll(() => downloads.length).toBe(args.count);
        for (const download of downloads) {
          expect(download.suggestedFilename()).toMatch(/\.mp4$/);
          expect((await stat(await download.path())).size).toBeGreaterThan(0);
        }
      } finally { page.off('download', onDownload); }
    },
    'scanner.stop': async () => {
      if (args.source === 'test_rta') await waitForApi(page, 'hls', () => button('scanner.stop'), { type: 'hlsStop' });
      else await button('scanner.stop');
      await expect(el('scanner.start')).toBeVisible();
      await expect.poll(() => videos.evaluateAll(nodes => nodes.every(v => v.paused && !v.srcObject && !v.getAttribute('src')))).toBe(true);
    },
  };
}

for (const scenario of catalog.testCases.workflows.filter(c => c.suite === 'workflows')) {
  test(`${scenario.title} [${scenario.id}]`, async ({ page, request, backend, baseURL }) => {
    if (scenario.workflow === 'hls') {
      const params = { type: 'hls' };
      if (scenario.args.key) Object.assign(params, { derived: 'true', rtaStreamKey: scenario.args.key });
      const response = await request.get(backend.origin + catalog.endpoints.hls.path, { params });
      await expect(response).toBeOK();
      expect(await response.text()).toContain('#EXTM3U');
      return;
    }
    await openHome(page, baseURL, { backend });
    const actions = actionsFor(page, scenario);
    for (const step of catalog.workflows[scenario.workflow].steps) {
      await test.step(step + ' — ' + catalog.functions[step].result, actions[step]);
    }
  });
}
