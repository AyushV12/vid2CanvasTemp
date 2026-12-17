const { test, expect } = require('@playwright/test');
const { catalog, element, openHome } = require('../support/page');

for (const scenario of catalog.testCases.static) {
  test(scenario.title, async ({ page, baseURL }) => {
    await openHome(page, baseURL, { campaigns: scenario.campaigns });
    await expect(element(page, 'home.brand')).toBeVisible();
    const table = element(page, 'home.table');
    await expect(table.getByRole('columnheader')).toHaveText(scenario.columns);
    const campaigns = scenario.campaigns || [];
    await expect(table.getByRole('row')).toHaveCount(1 + campaigns.length);
    for (const { name } of campaigns) {
      await expect(table.getByRole('cell', { name, exact: true })).toBeVisible();
    }
    if (scenario.select) {
      const toggle = element(page, 'home.select', { campaign: scenario.select });
      await toggle.check();
      await expect(toggle).toBeChecked();
    }
    for (const id of scenario.enabled) await expect(element(page, id)).toBeEnabled();
    for (const id of scenario.disabled) await expect(element(page, id)).toBeDisabled();
  });
}
