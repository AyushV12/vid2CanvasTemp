const fs = require('node:fs');
const path = require('node:path');
const master = require('../master.json');

const moduleDir = path.resolve(__dirname, '..');
const repo = path.dirname(moduleDir);

function ensure(condition, message) {
  if (!condition) throw new Error(message);
}

function compileCatalog(input = master) {
  ensure(input.version === 1, 'Unsupported master catalog version');
  const files = new Map();
  function source(file, anchor) {
    if (!files.has(file)) files.set(file, fs.readFileSync(path.join(repo, file), 'utf8').split(/\r?\n/));
    const lines = files.get(file);
    const exact = lines.findIndex(text => text.trim() === anchor);
    const line = 1 + (exact >= 0 ? exact : lines.findIndex(text =>
      !/^\s*(\/\/|\{?\/\*|\*)/.test(text) && text.includes(anchor)));
    ensure(anchor && line, `Source has changed: ${file} no longer contains ${JSON.stringify(anchor)}`);
    return { file, line, anchor };
  }

  const pages = {}, elements = {}, functions = {}, definitions = {}, endpoints = {};
  for (const [id, { file, anchor, meaning }] of Object.entries(input.definitions)) {
    definitions[id] = { meaning, source: source(file, anchor) };
  }
  for (const [id, endpoint] of Object.entries(input.endpoints)) {
    endpoints[id] = { ...endpoint, source: source(input.app.router, `"${endpoint.path}"`) };
  }
  for (const [id, page] of Object.entries(input.pages)) {
    pages[id] = { file: page.file, entries: page.entries.map(({ file, anchor }) => source(file, anchor)) };
    for (const [key, { anchor, ...locator }] of Object.entries(page.elements)) {
      ensure([locator.role, locator.label, locator.text, locator.css].filter(Boolean).length === 1, `Invalid locator: ${id}.${key}`);
      elements[`${id}.${key}`] = { ...locator, source: source(page.file, anchor || locator.name || locator.text) };
    }
    for (const [key, fn] of Object.entries(page.functions)) {
      const controls = fn.elements.map(control => `${id}.${control}`);
      controls.forEach(control => ensure(elements[control], `Unknown element ${control}`));
      fn.endpoints.forEach(api => ensure(endpoints[api], `Unknown endpoint ${api}`));
      functions[`${id}.${key}`] = { result: fn.result, elements: controls, endpoints: fn.endpoints, source: source(fn.file || page.file, fn.anchor) };
    }
  }
  const configSource = source(input.app.configSource.file, input.app.configSource.anchor);
  ensure(files.get(configSource.file)[configSource.line - 1].includes(input.app.localApiOrigin), 'Local API origin no longer matches common.js');
  const app = { ...input.app, configSource };
  const data = input.data;
  const staticCases = data.staticCases.map(({ id, title, fixture, select }) => {
    ensure(Object.hasOwn(data.campaigns, fixture), `Unknown campaign fixture ${fixture}`);
    const campaigns = data.campaigns[fixture];
    ensure(!select || campaigns?.some(row => row.name === select), `Missing selected campaign for ${id}`);
    const { withSelection, withoutSelection } = data.homeActions;
    [...withSelection, ...withoutSelection].forEach(key => ensure(elements[key], `Unknown action ${key}`));
    return { id, title, campaigns, select, columns: data.homeColumns,
      enabled: select ? withSelection : withoutSelection, disabled: select ? withoutSelection : withSelection };
  });
  const streams = data.streams.flatMap(({ counts, anchor, ...variant }) => {
    const evidence = source(input.pages.scanner.file, anchor);
    return counts.map(count => {
      ensure(Number.isInteger(count) && count >= 1 && count <= 10, `Invalid stream count for ${variant.id}`);
      ensure(variant.source !== 'test_rta' || count === 2, 'RTA always uses two panes');
      ensure(variant.source !== 'camera' || count === 1, 'Camera uses one pane');
      return { ...variant, count, evidence };
    });
  });
  const recordings = data.recordingCases.map(({ stream, count }) => {
    const variant = streams.find(v => v.id === stream && v.count === count);
    ensure(variant, `Unknown recording variant ${stream}/${count}`);
    return variant;
  });
  const variants = { streams, recordingCases: recordings, hlsKeys: data.hlsKeys.map(key => ({ id: key ? 'rta' + key : 'base', key })) };
  const workflowCases = [];
  for (const [workflow, spec] of Object.entries(input.workflows)) {
    spec.steps.forEach(step => ensure(functions[step], `Unknown workflow function ${step}`));
    (spec.endpoints || []).forEach(api => ensure(endpoints[api], `Unknown endpoint ${api}`));
    ensure(['workflows', 'media', 'catalog'].includes(spec.suite), `Unknown suite for ${workflow}`);
    if (spec.suite === 'catalog') continue;
    ensure(!spec.variants || variants[spec.variants], `Unknown variants for ${workflow}`);
    for (const args of spec.variants ? variants[spec.variants] : [{}]) {
      const suffix = [args.id, args.count].filter(value => value !== undefined).join('/');
      workflowCases.push({ id: [workflow, suffix].filter(Boolean).join('/'), workflow, title: spec.title, suite: spec.suite, args });
    }
  }
  ensure(new Set(workflowCases.map(c => c.id)).size === workflowCases.length, 'Duplicate workflow case ID');
  const gaps = input.gaps.map(({ anchor, ...gap }) => {
    ensure(elements[gap.element], `Unknown element ${gap.element}`);
    return { ...gap, source: source(input.pages.scanner.file, anchor) };
  });
  return { app, definitions, pages, elements, functions, endpoints, workflows: input.workflows,
    testData: data, testCases: { static: staticCases, workflows: workflowCases }, gaps };
}

if (require.main === module) {
  const catalog = compileCatalog();
  if (!process.argv.includes('--check')) {
    const dir = path.join(moduleDir, 'generated');
    fs.mkdirSync(dir, { recursive: true });
    for (const [name, content] of Object.entries(catalog)) {
      fs.writeFileSync(path.join(dir, name + '.json'), JSON.stringify(content, null, 2) + '\n');
    }
  }
  console.log(`${Object.keys(catalog.pages).length} views, ${Object.keys(catalog.elements).length} elements, ${catalog.testCases.static.length} static cases, ${catalog.testCases.workflows.length} workflow cases.`);
}

module.exports = { compileCatalog };
