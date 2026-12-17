const { execFileSync, spawn } = require('node:child_process');
const { once } = require('node:events');
const fs = require('node:fs/promises');
const net = require('node:net');
const os = require('node:os');
const path = require('node:path');
const { randomUUID } = require('node:crypto');
const { setTimeout: delay } = require('node:timers/promises');
const { test: base, expect } = require('@playwright/test');
const { compileCatalog } = require('../scripts/catalog');

const catalog = compileCatalog();
const clip = path.resolve(__dirname, '../fixtures/pattern.mp4');

async function freePort() {
  const socket = net.createServer();
  socket.listen(0, '127.0.0.1');
  await once(socket, 'listening');
  const port = socket.address().port;
  await new Promise((resolve, reject) => socket.close(error => error ? reject(error) : resolve()));
  return port;
}

async function runBackend(use) {
  const root = await fs.mkdtemp(path.join(os.tmpdir(), 'vid2canvas-e2e-'));
  let server, stopped;
  try {
    const assets = path.join(root, 'assets');
    const data = path.join(root, 'campaigns');
    await fs.cp(path.dirname(clip), assets, { recursive: true });
    // Keep a DTG3 producer alive long enough to serve and stop its rolling playlist.
    const sequence = path.join(assets, 'source.ffconcat');
    await fs.writeFile(sequence, 'ffconcat version 1.0\n' + "file 'pattern.mp4'\n".repeat(128));
    for (const row of catalog.testData.campaigns.sample) {
      await fs.mkdir(path.join(data, row.name), { recursive: true });
    }
    const executable = path.join(root, process.platform === 'win32' ? 'server.exe' : 'server');
    execFileSync('go', ['build', '-o', executable, './cmd/server'], {
      cwd: path.resolve(__dirname, '../../backend'), windowsHide: true, timeout: 120_000,
    });
    const port = await freePort();
    const origin = 'http://127.0.0.1:' + port;
    const streams = { default: origin + '/pattern.mp4', hls: origin + '/pattern.m3u8', hls_rta: origin + '/pattern.m3u8' };
    for (const variant of catalog.testData.streams) {
      const key = variant.query?.key;
      if (key) streams[variant.source === 'test_rta' ? 's3_rta' + key : key] = origin + '/pattern.mp4';
    }
    for (const key of catalog.testData.hlsKeys.filter(Boolean)) streams['hls_rta' + key] = origin + '/pattern.m3u8';
    await fs.writeFile(path.join(root, 'config.json'), JSON.stringify({ streams }));
    const token = randomUUID();
    await fs.writeFile(path.join(assets, 'test-instance.txt'), token);
    server = spawn(executable, ['-port', String(port)], {
      cwd: root, windowsHide: true, stdio: ['ignore', 'ignore', 'pipe'],
      env: { ...process.env, DATA_PATH: data, BUILD_DIR: assets, APP_PORT: String(port), RTSP_URL: sequence,
        EXTRACT_CSV_SAMPLE: '', SAVE_VIDEOS: 'false', TOOL_DIR: process.env.PW_MEDIA_TOOL_DIR || root,
        USE_BUNDLED_TOOLS: process.env.PW_MEDIA_TOOL_DIR ? 'true' : 'false' },
    });
    let stderr = '';
    server.stderr.on('data', chunk => { stderr = (stderr + chunk).slice(-4096); });
    stopped = once(server, 'close');
    await expect.poll(async () => {
      if (server.exitCode !== null) throw new Error('Test backend exited: ' + stderr);
      try { return await (await fetch(origin + '/test-instance.txt')).text(); }
      catch { return ''; }
    }, { timeout: 15_000, message: 'Wait for this worker’s private backend' }).toBe(token);
    await use({ origin });
  } finally {
    if (server && server.exitCode === null) server.kill();
    if (stopped) await stopped;
    await fs.rm(root, { recursive: true, force: true, maxRetries: 3, retryDelay: 200 });
  }
}

const test = base.extend({
  backend: [async ({}, use) => { await runBackend(use); }, { scope: 'worker', timeout: 150_000 }],
});

module.exports = { test, expect, clip };
