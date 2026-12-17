const path = require('node:path');
const { defineConfig } = require('@playwright/test');

const baseURL = 'http://localhost:' + (process.env.PW_PORT || '4173');
const slowMo = Number(process.env.PW_SLOW_MO || 0);

module.exports = defineConfig({
  testDir: './tests',
  fullyParallel: true,
  workers: 2,
  forbidOnly: !!process.env.CI,
  reporter: [['list'], ['html', { open: 'never' }]],
  use: { baseURL, browserName: 'chromium', channel: process.env.PW_BROWSER_CHANNEL,
    launchOptions: { slowMo }, trace: 'retain-on-failure', screenshot: 'only-on-failure' },
  projects: [
    { name: 'static', testMatch: 'static.spec.js' },
    { name: 'workflows', testMatch: 'workflows.spec.js', use: {
      launchOptions: { slowMo, args: ['--use-fake-device-for-media-stream'] },
      permissions: ['camera'],
    }, timeout: 60_000 },
    { name: 'media', testMatch: 'media.spec.js' },
  ],
  webServer: {
    command: 'node node_modules/react-scripts/scripts/start.js',
    cwd: path.resolve(__dirname, '../frontend'),
    url: baseURL,
    env: { BROWSER: 'none', CI: 'true', HOST: 'localhost', PORT: new URL(baseURL).port, PUBLIC_URL: '/' },
    timeout: 120_000,
  },
});
