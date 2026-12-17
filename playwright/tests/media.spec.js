const fs = require('node:fs/promises');
const { randomUUID } = require('node:crypto');
const { test, expect, clip } = require('../support/backend');
const { catalog } = require('../support/page');

for (const scenario of catalog.testCases.workflows.filter(c => c.suite === 'media')) {
  test(scenario.title, async ({ request, backend }) => {
    test.setTimeout(90_000);
    const url = id => backend.origin + catalog.endpoints[id].path;
    if (scenario.workflow === 'dtg3') {
      try {
        const start = await request.get(url('stream'), { params: { type: 'dtg3' } });
        await expect(start).toBeOK();
        const { hlsUrl } = await start.json();
        expect(new URL(hlsUrl).origin).toBe(backend.origin);
        await expect(await request.get(hlsUrl)).toBeOK();
      } finally {
        await expect(await request.get(url('hls'), { params: { type: 'hlsStop' } })).toBeOK();
      }
      return;
    }
    if (scenario.workflow !== 'mosaic') throw new Error('Unknown media workflow: ' + scenario.workflow);
    const campaign = 'Mosaic' + randomUUID().slice(0, 8);
    await expect(await request.post(url('campaignCreate'), { multipart: { campaign_name: campaign } })).toBeOK();
    const result = await request.post(url('dziCreate'), { timeout: 75_000, multipart: {
      campaign_name: campaign, ...catalog.testData.mosaic,
      video0: { name: 'pattern.mp4', mimeType: 'video/mp4', buffer: await fs.readFile(clip) },
    } });
    await expect(result).toBeOK();
    expect((await result.json()).dzi_image).toBeTruthy();
  });
}
