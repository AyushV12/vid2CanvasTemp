window.__WORKFLOW_RECORDER_CONFIG__ = {"endpoint":"http://127.0.0.1:8082","token":"96d40b72d605ee087c68a4b6488bf2c5eeadaf6a17b84d83"};
(() => {
function installDomReader(onClick) {
  const panel = '#workflow-recorder-panel';
  const controls = 'button,a,input,select,textarea,[role="button"],[role="switch"],[role="checkbox"]';
  const short = (v, limit = 350) => String(v || '').replace(/\s+/g, ' ').trim().slice(0, limit);
  const clean = text => short(text, 700).replace(/\b(Bearer\s+)\S+/gi, '$1[excluded]').replace(/\b(password|token|secret|api[_-]?key)\s*[:=]\s*\S+/gi, '$1=[excluded]');
  const visible = e => !e.closest(panel) && e.getClientRects().length > 0;
  const all = selector => [...document.querySelectorAll(selector)].filter(visible);
  function label(e) {
    const byId = (e.getAttribute('aria-labelledby') || '').split(' ').map(id => document.getElementById(id)?.textContent || '').join(' ');
    return clean(e.getAttribute('aria-label') || byId || [...(e.labels || [])].map(l => l.textContent).join(' ') ||
      e.getAttribute('placeholder') || e.title || e.getAttribute('alt') || e.getAttribute('name') || e.innerText || e.textContent || e.localName);
  }
  function matches(e, t) {
    if (e.localName !== t.tag || (e.getAttribute('role') || '') !== (t.role || '')) return false;
    if (t.href && e.href !== t.href) return false;
    // body labels and unlabelled contenteditable text include changing page content.
    return e === document.body || label(e) === t.label ||
      (e.isContentEditable && !e.hasAttribute('aria-label') && !e.hasAttribute('aria-labelledby') && !e.title && e.matches(t.selector));
  }
  function selectorOf(element) {
    if (element.id && !/^:r\w+:$/.test(element.id)) return '#' + CSS.escape(element.id);
    const segments = [];
    for (let node = element; node instanceof Element && node !== document.body && segments.length < 5; node = node.parentElement) {
      const peers = [...(node.parentElement?.children || [])].filter(other => other.tagName === node.tagName);
      segments.unshift(node.localName + (peers.length > 1 ? `:nth-of-type(${peers.indexOf(node) + 1})` : ''));
    }
    return segments.join(' > ');
  }
  function resolve(t, allowHidden = false) {
    const eligible = e => !e.closest(panel) && (visible(e) || (allowHidden && e.type === 'file')) && matches(e, t);
    const selector = t.selector || (t.tag === 'body' && 'body');
    const exact = selector ? [...document.querySelectorAll(selector)].filter(eligible) : [];
    if (exact.length === 1) return { element: exact[0], via: 'selector' };
    const named = [...document.getElementsByTagName(t.tag)].filter(eligible);
    if (named.length === 1 && t.label && t.label !== t.tag) return { element: named[0], via: 'label' };
    return { reason: named.length > 1 ? 'Ambiguous DOM target' : 'DOM target unavailable or changed' };
  }
  function value(e) {
    if (e.type === 'file') return [...e.files].map(f => ({ name: f.name, size: f.size, type: f.type }));
    if (['checkbox', 'radio'].includes(e.type)) return e.checked;
    if (e.multiple && e.localName === 'select') return [...e.selectedOptions].map(o => ({ value: o.value, label: short(o.text) }));
    return String(e.isContentEditable ? e.innerText : e.value ?? '').slice(0, 4000);
  }
  function difference(state) {
    if (short(document.title) !== state.title) return 'Page title differs';
    const same = (a,b) => JSON.stringify(a) === JSON.stringify(b);
    if (!same(all('h1,h2,h3,h4,h5,h6,[role="heading"]').slice(0,25).map(e => clean(e.innerText)), state.headings)) return 'Page headings differ';
    if (!same(all('[role="dialog"],[role="alert"],dialog').slice(0,10).map(e => clean(e.innerText)), state.dialogs)) return 'Visible dialogs differ';
    if (!same(all('tr').slice(0,50).map(row => [...row.querySelectorAll('th,td')].map(c => clean(c.innerText))), state.rows)) return 'Table rows differ';
    const live = all(controls).slice(0,120);
    if (live.length !== state.controls.length) return 'Visible control count differs';
    const seen = new Set();
    for (const t of state.controls) {
      const { element, reason } = resolve(t);
      if (!element || seen.has(element) || !live.includes(element)) return (reason || 'Control mismatch') + ': ' + t.label;
      seen.add(element);
      if ((!!element.disabled || element.getAttribute('aria-disabled') === 'true') !== t.disabled) return 'Control availability differs: ' + t.label;
      if ('value' in t && t.value !== '[excluded sensitive value]' && !same(value(element), t.value)) return 'Control value differs: ' + t.label;
    }
    return '';
  }
  const trackClick = event => {
    if (!(event.target instanceof Element) || event.target.closest(panel)) return;
    const el = event.target.closest(controls + ',canvas,[contenteditable="true"]') || event.target;
    const target = { selector: selectorOf(el), label: label(el), tag: el.localName };
    if (onClick) onClick(target);
    else window.__mweClick(target);
  };
  document.addEventListener('click', trackClick, true);
  const reader = {
    resolve, difference, value,
    rowText(e) { const row = e.closest('tr'); return row && [...row.querySelectorAll('th,td')].map(c => clean(c.innerText)); },
    close() { document.removeEventListener('click', trackClick, true); },
  };
  // Playwright callers resolve targets via page.evaluate; page replay uses
  // the returned reader directly so it does not disable the recorder panel.
  if (!onClick) window.__mwe = reader;
  return reader;
}
function workflowStepLabel({ type, details }) {
  const label = details.target?.label || details.target?.selector || '';
  switch (type) {
    case 'session_start': return 'Start workflow';
    case 'session_finish': return 'Finish workflow';
    case 'page_leave': return 'Leave screen';
    case 'recording_resumed': return 'Resume after page load';
    case 'page_state': return 'Screen state';
    case 'checkpoint': return 'Checkpoint · ' + (details.note || 'Screen state');
    case 'click': return 'Click ' + label;
    case 'field_change': return 'Set ' + label;
    case 'key': return 'Press ' + details.key + (label ? ' · ' + label : '');
    case 'scroll': return 'Scroll ' + label;
    case 'drag': return 'Drag ' + label;
    case 'request': return details.method + ' request · ' + (details.status ?? 'network error');
    default: return type.replaceAll('_', ' ');
  }
}

async function replayInPage({ events }, inputs, { observe, progress, saveResume, start = 0, observations = [] }) {
  const pause = ms => new Promise(resolve => setTimeout(resolve, ms));
  const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);
  async function waitFor(difference) {
    const deadline = Date.now() + 8000;
    for (;;) {
      if (unexpectedDialog || navigationError) throw new Error(unexpectedDialog || navigationError);
      if (navigating) return;
      const reason = difference();
      if (!reason) return;
      if (Date.now() >= deadline) throw new Error(reason);
      await pause(80);
    }
  }
  async function setField(element, event) {
    const d = event.details;
    const value = inputs.get(event.id) ?? d.value;
    const dispatch = eventType => element.dispatchEvent(new Event(eventType, { bubbles: true }));
    if (element.type === 'file') {
      const transfer = new DataTransfer();
      const files = inputs.get(event.id) || [];
      for (const file of files) transfer.items.add(file);
      element.files = transfer.files;
      dispatch('input');
      dispatch('change');
    } else if (typeof value === 'boolean') {
      if (element.checked !== value) element.click();
    } else if (element.localName === 'select') {
      const selected = Array.isArray(value) ? value.map(item => item.value) : [value];
      if (!same(reader.value(element), value)) {
        if (element.multiple) for (const option of element.options) option.selected = selected.includes(option.value);
        else element.value = value;
        dispatch('input');
        dispatch('change');
      }
    } else if (typeof value === 'string' && reader.value(element) !== value) {
      if (element.isContentEditable) element.textContent = value;
      else {
        const prototype = element.localName === 'textarea' ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
        Object.getOwnPropertyDescriptor(prototype, 'value').set.call(element, value);
      }
      dispatch('input');
      dispatch('change');
    }
    const expected = element.type === 'file' ? d.value : value;
    if (!same(reader.value(element), expected)) throw new Error('The field did not reach its recorded value');
  }
  async function act(element, event, viewport) {
    const d = event.details;
    const point = event.type === 'drag' ? d.from : d.target.position;
    if (event.type === 'drag' || (event.type === 'click' && d.target.tag === 'canvas')) {
      if (viewport && (innerWidth !== viewport.width || innerHeight !== viewport.height))
        throw new Error('Match the recorded viewport before replaying this gesture');
      const hit = point && document.elementsFromPoint(point.x, point.y).find(node => !node.closest('#workflow-recorder-panel'));
      if (!hit || !element.contains(hit))
        throw new Error('Recorded coordinates no longer hit the intended element');
    }
    switch (event.type) {
      case 'field_change':
        if (element.type !== 'file') element.focus({ preventScroll: true });
        await setField(element, event);
        break;
      case 'click': {
        element.focus({ preventScroll: true });
        if (d.target.tag === 'canvas') {
          const init = { bubbles: true, cancelable: true, clientX: point.x, clientY: point.y, pointerId: 1, pointerType: 'mouse', isPrimary: true };
          element.dispatchEvent(new PointerEvent('pointerdown', { ...init, buttons: 1 }));
          element.dispatchEvent(new PointerEvent('pointerup', init));
          element.dispatchEvent(new MouseEvent('click', init));
        } else element.click();
        break;
      }
      case 'key': {
        element.focus({ preventScroll: true });
        const key = d.key === 'Space' ? ' ' : d.key;
        const init = { key, bubbles: true, cancelable: true, ctrlKey: !!d.ctrl, altKey: !!d.alt, shiftKey: !!d.shift, metaKey: !!d.meta };
        element.dispatchEvent(new KeyboardEvent('keydown', init));
        element.dispatchEvent(new KeyboardEvent('keyup', init));
        break;
      }
      case 'scroll': {
        if (element.dispatchEvent(new WheelEvent('wheel', { bubbles: true, cancelable: true, deltaX: d.deltaX, deltaY: d.deltaY }))) {
          let scroller = element;
          while (scroller !== document.body && !/(auto|scroll)/.test(getComputedStyle(scroller).overflow)) scroller = scroller.parentElement;
          (scroller === document.body ? window : scroller).scrollBy(d.deltaX, d.deltaY);
        }
        break;
      }
      case 'drag': {
        const pointer = (type, p, buttons) => element.dispatchEvent(new PointerEvent(type, {
          bubbles: true, cancelable: true, clientX: p.x, clientY: p.y, buttons, pointerId: 1, pointerType: 'mouse', isPrimary: true,
        }));
        pointer('pointerdown', d.from, 1);
        const started = performance.now();
        try {
          for (const p of [...d.path, { ...d.to, ms: d.durationMs }]) {
            if (Number.isFinite(p.ms)) await pause(Math.max(0, p.ms - (performance.now() - started)));
            pointer('pointermove', p, 1);
          }
        } finally { pointer('pointerup', d.to, 0); }
        break;
      }
    }
  }

  if (location.href !== new URL(events[start].url).href) throw new Error('Open the recorded page before replaying: ' + events[start].url);
  if (events.some(event => new URL(event.url).origin !== location.origin))
    throw new Error('This recording switches to a different site. Replay in this tab supports one site.');
  const clicks = [];
  const reader = installDomReader(click => clicks.push(click));
  const expectedDialogs = events.slice(start).filter(e => e.type === 'alert' || e.type === 'confirm');
  let unexpectedDialog;
  let navigationError;
  let navigating = false;
  let current = start;
  function boundaryAt(index) {
    if (events[index]?.type === 'page_leave') index++;
    return events[index]?.type === 'recording_resumed' ? index : -1;
  }
  function keepPosition(index) {
    saveResume(index, events[index]);
    navigating = true;
  }
  function handleNavigation(event) {
    if (event.destination.sameDocument) return;
    const index = Math.max(boundaryAt(current + 1), boundaryAt(current));
    if (index >= 0 && index > start && event.destination.url === events[index].url) {
      if (navigating) return;
      try { keepPosition(index); return; }
      catch (error) { navigationError = error.message; }
    } else navigationError = 'Replay tried to navigate to an unrecorded page.';
    if (event.cancelable) event.preventDefault();
  }
  window.navigation?.addEventListener('navigate', handleNavigation);
  observe({
    event(type, details) { observations.push({ type, details }); },
    dialog(type, message) {
      const expected = expectedDialogs.shift();
      if (!expected || type !== expected.type || message !== expected.details.message) {
        unexpectedDialog = 'Unexpected browser dialog';
      } else observations.push({ type, details: { message, accepted: expected.details.accepted } });
      return !unexpectedDialog && expected.details.accepted;
    },
  });
  const initial = events.find(e => e.type === 'page_state');
  const final = events.findLast(e => e.type === 'page_state');
  let viewport;
  let rows = new Map();
  try {
    if (!start && initial) window.scrollTo(initial.details.viewport.scrollX, initial.details.viewport.scrollY);
    for (let index = start; index < events.length; index++) {
      if (navigating) return 'navigating';
      const event = events[index];
      current = index;
      progress(index, 'Running');
      const { type, details: d, url } = event;
      if (['page_state', 'checkpoint'].includes(type)) {
        const state = type === 'checkpoint' ? d.state : d;
        viewport = state.viewport;
        if (type === 'checkpoint' || event === initial || event === final) {
          await waitFor(() => (location.href !== url ? 'Recorded screen URL differs' : reader.difference(state)));
          if (navigating) return 'navigating';
          rows = new Map(state.controls.flatMap(t => {
            const { element } = reader.resolve(t);
            const row = element && reader.rowText(element);
            return row ? [[t.selector, row]] : [];
          }));
          progress(index, 'Verified');
          continue;
        }
      } else if (type === 'navigation') {
        await waitFor(() => location.href !== url && 'Recorded screen URL differs');
      } else if (type === 'page_leave' || (type === 'recording_resumed' && index !== start)) {
        const resume = boundaryAt(index);
        if (resume < 0) throw new Error('The recording does not show which page to resume on.');
        keepPosition(resume);
        if (location.href === events[resume].url) location.reload();
        else location.assign(events[resume].url);
        return 'navigating';
      } else if (['click', 'field_change', 'key', 'drag', 'scroll'].includes(type)) {
        const t = d.target;
        const duplicate = type === 'click' && t.position?.x === 0 && t.position?.y === 0
          ? clicks.findIndex(c => c.selector === t.selector && c.tag === t.tag && c.label === t.label) : -1;
        if (duplicate >= 0) {
          clicks.splice(duplicate, 1);
          progress(index, 'Already triggered');
          continue;
        }
        clicks.length = 0;
        let target;
        await waitFor(() => {
          if (location.href !== url) return 'Recorded action URL differs';
          const { element, reason } = reader.resolve(t, type === 'field_change' && Array.isArray(d.value));
          if (!element) return reason;
          if (element.matches(':disabled,[aria-disabled="true"]')) return 'Recorded control is disabled';
          target = element;
        });
        if (navigating) return 'navigating';
        const row = rows.get(t.selector);
        if (row && !same(row, reader.rowText(target))) throw new Error('The control now belongs to a different table row');
        progress(index, 'Running', target);
        await pause(220);
        if (navigating) return 'navigating';
        if (navigationError) throw new Error(navigationError);
        if (!target.isConnected) throw new Error('The target was replaced before the recorded action');
        await act(target, event, viewport);
        if (navigating) return 'navigating';
        if (type === 'click') clicks.shift();
      } else if (['request', 'error', 'alert', 'confirm'].includes(type)) {
        await waitFor(() => {
          const found = observations.findIndex(o => o.type === type && (
            type === 'request' ? o.details.method === d.method && o.details.url === d.url && (o.details.status ?? 0) === (d.status ?? 0) :
              o.details.message === d.message && (type !== 'confirm' || o.details.accepted === d.accepted)));
          if (found < 0) return 'Recorded ' + type + ' was not observed';
          observations.splice(found, 1);
        });
        if (navigating) return 'navigating';
        progress(index, 'Verified');
        continue;
      }
      if (unexpectedDialog || navigationError) throw new Error(unexpectedDialog || navigationError);
      progress(index, 'Done');
    }
  } catch (error) {
    progress(current, 'Stopped');
    throw error;
  } finally {
    observe(null);
    reader.close();
    window.navigation?.removeEventListener('navigate', handleNavigation);
  }
}

function mountWorkflowExecutor({ panel, post, observe }) {
  const details = document.createElement('details');
  details.style.cssText = 'margin-top:10px;padding-top:9px;border-top:1px solid #7285a1';
  const summary = document.createElement('summary');
  summary.textContent = 'Manual workflow executor';
  summary.style.cssText = 'font-weight:700;cursor:pointer';
  const form = document.createElement('form');
  form.style.cssText = 'display:grid;gap:7px;width:300px;max-width:100%;margin-top:8px';
  const pickerLabel = document.createElement('label');
  pickerLabel.textContent = 'Saved recording';
  const picker = document.createElement('select');
  picker.style.cssText = 'display:block;width:100%;margin-top:3px;font:inherit';
  pickerLabel.append(picker);
  const fields = document.createElement('div');
  fields.style.cssText = 'display:grid;gap:7px;max-height:28vh;overflow:auto';
  fields.hidden = true;
  const actions = document.createElement('div');
  actions.style.cssText = 'display:flex;flex-wrap:wrap;gap:6px';
  const runButton = document.createElement('button');
  runButton.type = 'submit';
  runButton.textContent = 'Replay';
  const cancelResume = document.createElement('button');
  cancelResume.type = 'button';
  cancelResume.textContent = 'Cancel resume';
  const refreshButton = document.createElement('button');
  refreshButton.type = 'button';
  refreshButton.textContent = 'Refresh recordings';
  for (const button of [runButton, cancelResume, refreshButton]) {
    button.style.cssText = 'border:1px solid #a9b8cf;border-radius:6px;background:#f4f7fc;color:#132138;padding:6px 10px;font:600 13px system-ui';
  }
  const status = document.createElement('div');
  status.setAttribute('role', 'status');
  status.style.cssText = 'white-space:pre-wrap;overflow-wrap:anywhere;max-height:22vh;overflow:auto';
  const timeline = document.createElement('ol');
  timeline.setAttribute('aria-label', 'Replay steps');
  timeline.style.cssText = 'margin:0;padding-left:24px;max-height:26vh;overflow:auto;overflow-wrap:anywhere';
  const outline = document.createElement('div');
  outline.hidden = true;
  outline.style.cssText = 'position:fixed;z-index:1;pointer-events:none;box-sizing:border-box;border:3px solid #ffd15a;border-radius:4px';
  actions.append(runButton, cancelResume, refreshButton);
  form.append(pickerLabel, fields, actions, status, timeline);
  details.append(summary, form);
  panel.append(details, outline);

  let recording = false;
  let loading = false;
  let running = false;
  let plan;
  let inputs = [];
  let inputSession;
  const resumeKey = 'vid2canvas-workflow-replay';
  let pending;
  try {
    const saved = JSON.parse(sessionStorage.getItem(resumeKey));
    if (saved && typeof saved.session === 'string' && Number.isInteger(saved.index) && saved.index >= 0 && typeof saved.event === 'string') pending = saved;
  } catch { /* Replay without a reload remains available. */ }
  const observations = [];
  if (pending) observe({ event(type, details) { observations.push({ type, details }); } });
  let results = [];
  function sync(isRecording = recording) {
    recording = isRecording;
    picker.disabled = loading || running || !!pending || !picker.value;
    refreshButton.disabled = loading || running;
    runButton.disabled = recording || running || loading || !plan;
    runButton.textContent = pending ? 'Resume replay' : 'Replay';
    cancelResume.hidden = !pending || running;
    cancelResume.disabled = loading;
    runButton.title = recording ? 'Finish recording before replaying' : '';
  }
  function showSteps() {
    timeline.replaceChildren(...(plan?.events || []).map((event, index) => {
      const row = document.createElement('li');
      const previous = results[index];
      row.textContent = workflowStepLabel(event) + (previous ? ' · ' + previous : '');
      return row;
    }));
    timeline.scrollTop = 0;
  }
  function progress(index, state, target) {
    if (state !== 'Running') results[index] = state;
    const row = timeline.children[index];
    row.textContent = workflowStepLabel(plan.events[index]) + ' · ' + state;
    row.style.color = state === 'Running' ? '#ffd15a' : state === 'Stopped' ? '#ffb6a9' : '';
    if (state === 'Running') {
      if (row.offsetTop < timeline.scrollTop) timeline.scrollTop = row.offsetTop;
      if (row.getBoundingClientRect().bottom > timeline.getBoundingClientRect().bottom) timeline.scrollTop += row.getBoundingClientRect().bottom - timeline.getBoundingClientRect().bottom;
    }
    const box = target?.getBoundingClientRect();
    outline.hidden = !box || !box.width || !box.height;
    if (!outline.hidden) Object.assign(outline.style, {
      left: box.left + 'px', top: box.top + 'px', width: box.width + 'px', height: box.height + 'px',
    });
  }
  function addField(text, type) {
    const label = document.createElement('label');
    label.textContent = text;
    const input = document.createElement('input');
    input.type = type;
    input.required = true;
    input.autocomplete = 'off';
    input.style.cssText = 'display:block;width:100%;box-sizing:border-box;margin-top:3px;font:inherit';
    label.append(input);
    fields.append(label);
    return input;
  }
  function setInputs(data, start = 0) {
    inputs = [];
    fields.replaceChildren();
    const byId = new Map((data?.events || []).slice(start).map(event => [event.id, event.details]));
    for (const item of data?.inputs || []) {
      if (!byId.has(item.id)) continue;
      const { target, value } = byId.get(item.id);
      const elements = item.kind === 'values' ? [addField(target.label || target.selector, 'password')] :
        value.map(file => addField('Choose ' + file.name, 'file'));
      inputs.push({ ...item, expected: value, elements });
    }
    fields.hidden = inputs.length === 0;
  }
  async function loadInputs() {
    const id = picker.value;
    plan = undefined;
    inputSession = undefined;
    setInputs();
    sync();
    showSteps();
    if (!id) return;
    const data = await post('/replay/plan', { session: id });
    const index = pending?.index ?? 0;
    const resumeEvent = data.events[index];
    if (pending && (resumeEvent?.id !== pending.event || new URL(resumeEvent.url).href !== location.href))
      throw new Error('The saved replay position no longer matches this workflow and page.');
    if (pending) setInputs(data, index);
    inputSession = id;
    plan = data;
    results = pending?.results || [];
    showSteps();
  }
  async function refresh({ selectionOnly = false } = {}) {
    if (loading || running) return;
    loading = true;
    sync();
    try {
      if (!selectionOnly) {
        const data = await post('/replay/recordings', {});
        const selected = pending?.session || picker.value;
        picker.replaceChildren(...data.recordings.map(item => {
          const option = document.createElement('option');
          option.value = item.id;
          option.textContent = item.name + ' · ' + new Date(item.finishedAt).toLocaleString();
          return option;
        }));
        if (data.recordings.some(item => item.id === selected)) picker.value = selected;
        else if (pending) throw new Error('Could not find the recording to resume.');
      }
      if (inputSession !== picker.value || selectionOnly) await loadInputs();
      status.textContent = pending && inputs.length ? 'Supply the remaining inputs to continue replay.' :
        picker.value ? (recording ? 'Finish recording before replaying.' : '') : 'Finish a recording to replay it here.';
    } catch (error) {
      status.textContent = error.message;
    } finally {
      loading = false;
      sync();
    }
    if (pending && !inputs.length && plan && !recording) runReplay();
  }
  details.addEventListener('toggle', () => { if (details.open) refresh(); });
  refreshButton.addEventListener('click', () => refresh());
  picker.addEventListener('change', () => refresh({ selectionOnly: true }));
  function clearResume() {
    if (!pending) return;
    sessionStorage.removeItem(resumeKey);
    pending = undefined;
  }
  async function runReplay() {
    if (runButton.disabled) return;
    running = true;
    sync();
    let navigating = false;
    const start = pending?.index || 0;
    try {
      const runtime = new Map();
      for (const { id, kind, elements, expected } of inputs) {
        if (kind === 'values') runtime.set(id, elements[0].value);
        else {
          const files = elements.map(input => input.files[0]);
          if (files.some((file, i) => !file || file.name !== expected[i].name || file.size !== expected[i].size))
            throw new Error('Choose the recorded file with the matching name and size');
          runtime.set(id, files);
        }
      }
      for (const item of inputs) for (const input of item.elements) input.value = '';
      if (!pending) results = [];
      clearResume();
      showSteps();
      status.textContent = 'Replaying “' + plan.name + '” in this page…';
      navigating = await replayInPage(plan, runtime, {
        observe, progress, start, observations: observations.splice(0),
        saveResume(index, event) {
          const done = Array.from({ length: index }, (_, i) => results[i] || 'Done');
          sessionStorage.setItem(resumeKey, JSON.stringify({ session: picker.value, index, event: event.id, results: done }));
        },
      }) === 'navigating';
      status.textContent = navigating ? 'Reloading to continue the workflow…' :
        'Completed “' + plan.name + '” · ' + plan.events.length + ' recorded events processed.';
    } catch (error) {
      status.textContent = 'Stopped · ' + error.message;
    } finally {
      running = navigating;
      if (!navigating && !pending) setInputs();
      outline.hidden = true;
      sync();
    }
  }
  function startOnRecordedPage() {
    const start = plan.events[0];
    const url = new URL(start.url);
    if (url.origin !== location.origin) {
      status.textContent = 'Open the recorded site before replaying: ' + url.origin;
      return;
    }
    try {
      sessionStorage.setItem(resumeKey, JSON.stringify({ session: picker.value, index: 0, event: start.id }));
      running = true;
      sync();
      status.textContent = 'Loading the recorded starting page…';
      if (location.href === url.href) location.reload();
      else if (location.pathname === url.pathname && location.search === url.search) {
        history.replaceState(history.state, '', url.href);
        location.reload();
      } else location.assign(url.href);
    } catch (error) {
      running = false;
      sync();
      status.textContent = error.message;
    }
  }
  form.addEventListener('submit', event => {
    event.preventDefault();
    if (runButton.disabled) return;
    if (pending) runReplay();
    else startOnRecordedPage();
  });
  cancelResume.addEventListener('click', () => {
    clearResume();
    observations.length = 0;
    observe(null);
    inputSession = undefined;
    refresh();
  });
  sync();
  details.open = true;
  return {
    sync,
    saved() { if (details.open) refresh(); },
  };
}

(() => {
  'use strict';
  if (window.__workflowRecorderInstalled || window.__mwe) return;
  window.__workflowRecorderInstalled = true;
  const config = window.__WORKFLOW_RECORDER_CONFIG__;
  if (!config || !['localhost', '127.0.0.1'].includes(location.hostname)) return;
  const nativeFetch = window.fetch.bind(window);
  const nativeAlert = window.alert.bind(window);
  const nativeConfirm = window.confirm.bind(window);
  const nativePrompt = window.prompt.bind(window);
  const storageKey = 'vid2canvas-manual-workflow-session';
  const pendingKey = 'vid2canvas-manual-workflow-pending';
  const sensitive = /password|passwd|secret|token|api.?key|authorization|credential|otp|one.?time|credit.?card|card.?number|cvc|cvv|pin(?:code)?/i;
  let session = null;
  let pending = [];
  let flushing = false;
  let submittingFinish = false;
  let connected = false;
  let total = 0;
  let screenSignature = '';
  let screenTimer;
  let fieldTimer;
  let activeField;
  let committedFields = new WeakMap();
  let wheelTimer;
  let wheel = null;
  let drag = null;
  let replayObserver;
  const short = (value, limit = 350) => String(value || '').replace(/\s+/g, ' ').trim().slice(0, limit);
  const redactText = text => short(text, 700).replace(/\b(Bearer\s+)\S+/gi, '$1[excluded]').replace(/\b(password|token|secret|api[_-]?key)\s*[:=]\s*\S+/gi, '$1=[excluded]');
  try { session = JSON.parse(sessionStorage.getItem(storageKey)); pending = JSON.parse(sessionStorage.getItem(pendingKey) || '[]'); } catch { /* unavailable storage */ }

  const panel = document.createElement('aside');
  panel.id = 'workflow-recorder-panel';
  panel.setAttribute('aria-label', 'Manual workflow recorder and executor');
  panel.style.cssText = 'position:fixed;right:12px;bottom:12px;z-index:2147483647;background:#152235;color:white;border:1px solid #7285a1;border-radius:12px;padding:12px;font:13px system-ui;box-shadow:0 3px 16px #0004;max-width:calc(100vw - 48px)';
  const title = document.createElement('strong');
  title.textContent = 'Manual workflow recorder';
  const status = document.createElement('div');
  status.setAttribute('role', 'status');
  status.style.cssText = 'margin:6px 0 10px;max-width:360px';
  const buttons = document.createElement('div');
  buttons.style.cssText = 'display:flex;flex-wrap:wrap;gap:6px';
  function button(label, handler) {
    const element = document.createElement('button');
    element.type = 'button'; element.textContent = label;
    element.style.cssText = 'border:1px solid #a9b8cf;border-radius:6px;background:#f4f7fc;color:#132138;padding:6px 10px;font:600 13px system-ui;cursor:pointer';
    element.addEventListener('click', handler); buttons.append(element); return element;
  }
  const startButton = button('Start', start);
  const checkpointButton = button('Checkpoint', checkpoint);
  const finishButton = button('Finish', finish);
  button('Review', () => window.open(config.endpoint + '/', '_blank', 'noopener'));
  panel.append(title, status, buttons); document.body.append(panel);
  let replayPanel;
  replayPanel = typeof mountWorkflowExecutor === 'function' ? mountWorkflowExecutor({
    panel, post,
    observe(observer) { replayObserver = observer; update(); },
  }) : undefined;

  function persist() {
    try {
      if (session) sessionStorage.setItem(storageKey, JSON.stringify(session)); else sessionStorage.removeItem(storageKey);
      sessionStorage.setItem(pendingKey, JSON.stringify(pending));
    } catch { /* requests still persist events when storage is unavailable */ }
  }
  function update(message) {
    status.textContent = message || (session?.finishing
      ? (submittingFinish ? 'Saving workflow…' : 'Click Finish to retry saving')
      : session ? `● Recording · ${total} saved · ${pending.length} pending${connected ? '' : ' · reconnecting'}` : connected ? 'Ready · click Start before your demo' : 'Connecting to local recorder…');
    startButton.disabled = !!session || !!replayObserver || !connected;
    checkpointButton.disabled = !session || !!session.finishing;
    finishButton.disabled = !session || submittingFinish;
    replayPanel?.sync(!!session);
  }
  function urlOf(value) {
    try {
      const url = new URL(value, location.href);
      for (const key of [...url.searchParams.keys()]) if (sensitive.test(key)) url.searchParams.set(key, '[excluded]');
      url.username = ''; url.password = '';
      if (sensitive.test(url.hash)) url.hash = '#[excluded]';
      return url.href;
    } catch { return '[unavailable URL]'; }
  }
  function visible(element) { return element instanceof Element && !panel.contains(element) && element.getClientRects().length > 0; }
  function selector(element) {
    if (element.id && !/^:r\w+:$/.test(element.id)) return '#' + CSS.escape(element.id);
    const segments = [];
    for (let node = element; node instanceof Element && node !== document.body && segments.length < 5; node = node.parentElement) {
      const peers = node.parentElement ? [...node.parentElement.children].filter(e => e.tagName === node.tagName) : [];
      segments.unshift(node.tagName.toLowerCase() + (peers.length > 1 ? `:nth-of-type(${peers.indexOf(node) + 1})` : ''));
    }
    return segments.join(' > ');
  }
  function labelOf(element) {
    const labelled = (element.getAttribute('aria-labelledby') || '').split(' ').map(id => document.getElementById(id)?.textContent || '').join(' ');
    const label = element.getAttribute('aria-label') || labelled || [...(element.labels || [])].map(e => e.textContent).join(' ') || element.getAttribute('placeholder') || element.getAttribute('title') || element.getAttribute('alt') || element.getAttribute('name') || element.innerText || element.textContent;
    return redactText(label || element.tagName.toLowerCase());
  }
  function isSensitive(element) { return element.type === 'password' || sensitive.test([element.name, element.id, element.autocomplete, labelOf(element)].join(' ')); }
  function fieldValue(element) {
    if (isSensitive(element)) return '[excluded sensitive value]';
    if (element.type === 'file') return [...(element.files || [])].map(file => ({ name: file.name, size: file.size, type: file.type }));
    if (['checkbox', 'radio'].includes(element.type)) return element.checked;
    if (element instanceof HTMLSelectElement && element.multiple) return [...element.selectedOptions].map(option => ({ value: option.value, label: short(option.text) }));
    return String(element.isContentEditable ? element.innerText : element.value ?? '').slice(0, 4000);
  }
  function targetOf(element, event) {
    if (!(element instanceof Element)) return { label: 'document' };
    const target = element.closest('button,a,input,select,textarea,[role="button"],[role="switch"],[role="checkbox"],canvas,[contenteditable="true"]') || element;
    const output = { label: labelOf(target), tag: target.tagName.toLowerCase(), role: target.getAttribute('role') || '', selector: selector(target) };
    if (event) output.position = { x: Math.round(event.clientX), y: Math.round(event.clientY) };
    if (target instanceof HTMLAnchorElement) output.href = urlOf(target.href);
    return output;
  }
  function pageState() {
    return {
      title: short(document.title),
      headings: [...document.querySelectorAll('h1,h2,h3,h4,h5,h6,[role="heading"]')].filter(visible).map(e => redactText(e.innerText)).slice(0, 25),
      controls: [...document.querySelectorAll('button,a,input,select,textarea,[role="button"],[role="switch"],[role="checkbox"]')].filter(visible).slice(0, 120).map(element => {
        const control = { ...targetOf(element), disabled: !!element.disabled || element.getAttribute('aria-disabled') === 'true' };
        if (element.matches('input,select,textarea')) control.value = fieldValue(element);
        return control;
      }),
      rows: [...document.querySelectorAll('tr')].filter(visible).slice(0, 50).map(row => [...row.querySelectorAll('th,td')].map(cell => redactText(cell.innerText))),
      dialogs: [...document.querySelectorAll('[role="dialog"],[role="alert"],dialog')].filter(visible).map(e => redactText(e.innerText)).slice(0, 10),
      viewport: { width: innerWidth, height: innerHeight, scrollX: Math.round(scrollX), scrollY: Math.round(scrollY) },
    };
  }
  function record(type, details) {
    if (replayObserver && (type === 'request' || type === 'error')) replayObserver.event(type, details);
    if (!session || session.finishing) return;
    pending.push({ id: crypto.randomUUID(), type, at: new Date().toISOString(), url: urlOf(location.href), details });
    persist(); update();
  }
  async function post(route, body) {
    const response = await nativeFetch(config.endpoint + route, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ token: config.token, ...body }) });
    const data = await response.json();
    if (!response.ok) throw new Error(data.error || 'Recorder connection failed');
    return data;
  }
  async function flush() {
    if (flushing || !session || !pending.length) return;
    flushing = true;
    const currentSession = session.id;
    const batch = pending.slice(0, 40);
    try {
      const result = await post('/events', { session: currentSession, events: batch });
      const sent = new Set(batch.map(e => e.id));
      pending = pending.filter(e => !sent.has(e.id));
      total = result.eventCount; connected = true;
    } catch (error) { connected = false; update('Recording · events buffered locally · ' + short(error.message)); }
    finally { flushing = false; persist(); update(); }
  }
  async function start() {
    const name = nativePrompt('Name this manual demo or workflow:', 'Vid2Canvas manual demo');
    if (!name) return;
    try {
      session = await post('/session', { name }); pending = []; total = 0; screenSignature = ''; committedFields = new WeakMap(); persist();
      record('session_start', { name }); record('page_state', pageState()); await flush(); update();
    } catch (error) { update('Could not start: ' + short(error.message)); }
  }
  function commitField() {
    clearTimeout(fieldTimer);
    if (!activeField) return;
    const element = activeField;
    activeField = null;
    captureField(element);
  }
  function captureField(element) {
    if (!session || session.finishing) return;
    const value = fieldValue(element);
    const signature = JSON.stringify(value);
    if (committedFields.get(element) === signature) return;
    committedFields.set(element, signature);
    record('field_change', { target: targetOf(element), value, redacted: isSensitive(element) });
  }
  function checkpoint() {
    const note = nativePrompt('Name this checkpoint; optionally describe the intended result:', 'Workflow checkpoint');
    if (note === null) return;
    commitField(); record('checkpoint', { note: redactText(note), state: pageState() }); flush();
  }
  async function finish() {
    if (!session || submittingFinish) return;
    submittingFinish = true;
    if (!session.finishing) {
      commitField(); record('page_state', pageState()); record('session_finish', {});
      session.finishing = true;
      persist();
    }
    update();
    try {
      // A previous upload may still be in flight; preserve every pending event.
      while (flushing) await new Promise(resolve => setTimeout(resolve, 50));
      while (pending.length) { await flush(); if (!connected) throw new Error('Events are buffered; reconnect and click Finish again.'); }
      await post('/finish', { session: session.id });
      session = null; pending = []; persist(); update('Saved · workflow notes and raw events are available in Review');
      replayPanel?.saved();
    } catch (error) { status.textContent = short(error.message); }
    finally {
      submittingFinish = false;
      finishButton.disabled = !session;
    }
  }
  document.addEventListener('click', event => {
    if (panel.contains(event.target)) return;
    commitField(); record('click', { target: targetOf(event.target, event) });
  }, true);
  document.addEventListener('input', event => {
    if (panel.contains(event.target) || !event.target.matches('input,select,textarea,[contenteditable="true"]')) return;
    if (activeField && activeField !== event.target) commitField();
    committedFields.delete(event.target);
    activeField = event.target; clearTimeout(fieldTimer); fieldTimer = setTimeout(commitField, 300);
  }, true);
  document.addEventListener('change', event => {
    if (panel.contains(event.target) || !event.target.matches('input,select,textarea')) return;
    if (activeField === event.target) { commitField(); return; }
    captureField(event.target);
  }, true);
  document.addEventListener('keydown', event => {
    if (panel.contains(event.target)) return;
    if (['Enter', 'Escape', 'Tab', 'ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'Home', 'End', 'PageUp', 'PageDown', ' '].includes(event.key) && !isSensitive(event.target)) {
      if (event.key === 'Enter' || event.key === 'Tab' || event.key === 'Escape') commitField();
      record('key', { key: event.key === ' ' ? 'Space' : event.key, target: targetOf(event.target), ctrl: event.ctrlKey, alt: event.altKey, shift: event.shiftKey, meta: event.metaKey });
    }
  }, true);
  document.addEventListener('pointerdown', event => {
    if (!session || panel.contains(event.target)) return;
    drag = { target: targetOf(event.target), from: { x: event.clientX, y: event.clientY }, path: [], start: performance.now(), last: 0 };
  }, true);
  document.addEventListener('pointermove', event => {
    if (drag && performance.now() - drag.last > 50) {
      drag.path.push({ x: Math.round(event.clientX), y: Math.round(event.clientY), ms: Math.round(performance.now() - drag.start) });
      drag.last = performance.now();
    }
  }, { capture: true, passive: true });
  document.addEventListener('pointerup', event => {
    if (!drag) return;
    if (Math.hypot(event.clientX - drag.from.x, event.clientY - drag.from.y) > 5) record('drag', { target: drag.target, from: drag.from, to: { x: event.clientX, y: event.clientY }, path: drag.path.slice(0, 500), durationMs: Math.round(performance.now() - drag.start) });
    drag = null;
  }, true);
  document.addEventListener('wheel', event => {
    if (!session || panel.contains(event.target)) return;
    if (!wheel) wheel = { target: targetOf(event.target), deltaX: 0, deltaY: 0 };
    wheel.deltaX += event.deltaX; wheel.deltaY += event.deltaY;
    clearTimeout(wheelTimer); wheelTimer = setTimeout(() => { record('scroll', wheel); wheel = null; }, 250);
  }, { capture: true, passive: true });
  for (const method of ['pushState', 'replaceState']) {
    const original = history[method].bind(history);
    history[method] = function (...args) { const result = original(...args); record('navigation', { reason: method }); return result; };
  }
  for (const event of ['popstate', 'hashchange']) window.addEventListener(event, () => record('navigation', { reason: event }));
  window.addEventListener('pagehide', () => {
    commitField(); record('page_leave', {});
    if (session && pending.length) navigator.sendBeacon(config.endpoint + '/events', JSON.stringify({ token: config.token, session: session.id, events: pending.slice(0, 40) }));
  });
  window.addEventListener('error', event => record('error', { message: redactText(event.message) }));
  window.addEventListener('unhandledrejection', event => record('error', { message: redactText(String(event.reason?.message || event.reason)) }));
  window.alert = function (message) {
    if (replayObserver?.dialog) { replayObserver.dialog('alert', redactText(message)); return; }
    record('alert', { message: redactText(message) }); flush(); return nativeAlert(message);
  };
  window.confirm = function (message) {
    if (replayObserver?.dialog) return replayObserver.dialog('confirm', redactText(message));
    const accepted = nativeConfirm(message); record('confirm', { message: redactText(message), accepted }); return accepted;
  };
  window.fetch = async function (input, init) {
    const started = performance.now();
    const url = urlOf(typeof input === 'string' || input instanceof URL ? input : input.url);
    const method = init?.method || input?.method || 'GET';
    try {
      const response = await nativeFetch(input, init);
      record('request', { method, url, status: response.status, durationMs: Math.round(performance.now() - started) });
      return response;
    } catch (error) { record('request', { method, url, error: redactText(error.message), durationMs: Math.round(performance.now() - started) }); throw error; }
  };
  const originalOpen = XMLHttpRequest.prototype.open;
  const originalSend = XMLHttpRequest.prototype.send;
  const xhrInfo = new WeakMap();
  XMLHttpRequest.prototype.open = function (method, url, ...args) { xhrInfo.set(this, { method, url: urlOf(url) }); return originalOpen.call(this, method, url, ...args); };
  XMLHttpRequest.prototype.send = function (...args) {
    const info = xhrInfo.get(this) || {};
    const started = performance.now();
    this.addEventListener('loadend', () => record('request', { ...info, status: this.status, durationMs: Math.round(performance.now() - started) }), { once: true });
    return originalSend.apply(this, args);
  };
  new MutationObserver(mutations => {
    if (!session || mutations.every(m => panel.contains(m.target))) return;
    clearTimeout(screenTimer);
    screenTimer = setTimeout(() => {
      const state = pageState();
      const signature = JSON.stringify(state);
      if (signature !== screenSignature) { screenSignature = signature; record('page_state', state); }
    }, 350);
  }).observe(document.body, { subtree: true, childList: true, attributes: true, characterData: true });
  async function health() {
    try { connected = (await nativeFetch(config.endpoint + '/health')).ok; } catch { connected = false; }
    update();
  }
  if (session) { record('recording_resumed', {}); record('page_state', pageState()); }
  setInterval(flush, 800);
  setInterval(health, 5000);
  health(); update();
})();

})();