// Brenner:IO – web interface without a framework. Every page is a function that renders its HTML
// and optionally updates it when new values arrive.
import { LANG, LOCALE, setLang, tr, trServer } from './i18n.js';

const $ = (s, w = document) => w.querySelector(s);
const $$ = (s, w = document) => [...w.querySelectorAll(s)];
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
const fmt = (x, n = 1, min = n) => x == null || Number.isNaN(x) ? '–' : new Intl.NumberFormat(LOCALE, { minimumFractionDigits: min, maximumFractionDigits: n }).format(x);
const euro = x => new Intl.NumberFormat(LOCALE, { style: 'currency', currency: 'EUR' }).format(x);
const clock = t => new Date(t * 1000).toLocaleTimeString(LOCALE, { hour: '2-digit', minute: '2-digit' });
const date = (t, o = { day: 'numeric', month: 'short' }) => new Date(t * 1000).toLocaleDateString(LOCALE, o);
const dayTime = t => new Date(t * 1000).toDateString() === new Date().toDateString() ? tr('today {x}', { x: clock(t) }) : `${date(t)}, ${clock(t)}`;
// "1.200" liters are twelve hundred in German, "1,200" in English. For price and flow rate (decimal = true) both characters are a decimal point.
const parseInput = (s, decimal) => {
  s = String(s).trim(); if (!s) return 0;
  if (decimal) return Number(s.replace(',', '.'));
  const [group, point] = LANG === 'de' ? ['.', ','] : [',', '.'];
  return Number(s.includes(point) || new RegExp(`^\\d{1,3}(\\${group}\\d{3})+$`).test(s) ? s.replaceAll(group, '').replace(point, '.') : s.replace(',', '.'));
};
// 55.25, 55.50 and 55.75 instead of rounded and seemingly uneven labels
const axisDecimals = list => [0, 1].find(n => list.every(v => Math.abs(v * 10 ** n - Math.round(v * 10 ** n)) < 1e-6)) ?? 2;
function duration(s) {
  s = Math.max(0, s);
  if (s < 60) return tr('less than a minute');
  const m = Math.floor(s / 60), h = Math.floor(m / 60), d = Math.floor(h / 24);
  if (d > 1) return tr('{n} days', { n: d });
  if (h > 0) return h === 1 && m % 60 === 0 ? tr('one hour') : `${h} h ${m % 60} min`;
  return m === 1 ? tr('one minute') : tr('{n} minutes', { n: m });
}

let Z = null, source = null, page = null, clockOffset = 0;

async function api(path, data, kind) {
  const o = data === undefined && !kind ? {} : { method: kind || 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(data ?? {}) };
  let r;
  try { r = await fetch('api/' + path, o); } catch { throw new Error(tr('The server does not respond')); }
  const j = await r.json().catch(() => null);
  if (r.status === 401) { boot(); throw new Error(tr('Please log in')); }
  if (!r.ok) throw new Error(trServer(j?.error) || tr('Error {x}', { x: r.status }));
  return j;
}
let toastTimer;
function toast(t) { $('#toast').textContent = t; clearTimeout(toastTimer); toastTimer = setTimeout(() => $('#toast').textContent = '', 3500); }

// --- Live values
const w = k => Z?.values?.[k];
const numValue = k => { const x = w(k)?.value; return typeof x === 'number' ? x : null; };
const isFault = s => typeof s === 'string' && s !== '' && s.toLowerCase() !== 'none';

function connecting() {
  source?.close();
  source = new EventSource('api/live');
  source.onmessage = e => { const was = Z?.mode; Z = JSON.parse(e.data); clockOffset = Z.time - Date.now() / 1000; notice(); if (was !== Z.mode && !location.hash.startsWith('#setup')) route(); else page?.update?.(); };
  source.onerror = () => { if (source.readyState === 2) setTimeout(boot, 3000); showNotice(tr('The web interface has lost its connection to the server.'), 'bad'); };
}
function showNotice(html, kind = '') { const h = $('#notice'); if (h.dataset.t !== html + kind) { h.dataset.t = html + kind; h.innerHTML = html; h.className = kind; } h.hidden = !html; }
function notice() {
  const v = Z.connection.state, st = w('fault')?.value;
  if (Z.mode === 'demo') return showNotice('<span>' + tr('Demo: these values are made up.') + '</span><a href="#setup">' + tr('Set up your own device') + '</a>');
  if (Z.mode === 'device' && v === 'disconnected') return showNotice(`<span>${esc(sentence(trServer(Z.connection.text)))}</span><a href="#setup">${tr('Check')}</a>`, 'bad');
  if (Z.connection.simulated) return showNotice('<span>' + tr('Test: the device makes these values up. They do not come from a boiler.') + '</span><a href="#setup">' + tr('Switch to real operation') + '</a>');
  if (Z.connection.test_data) return showNotice('<span>' + tr('The recording still contains made-up values from the test.') + '</span><a href="#setup" data-to="recording">' + tr('Delete them') + '</a>');
  if (isFault(st)) return showNotice(`<span>⚠ ${tr('Boiler fault: {x}', { x: esc(trServer(st)) })}</span>`, 'bad');
  if (v === 'connected' && w('ems_bus')?.value === false) return showNotice('<span>' + tr('The device is running but receives nothing from the boiler. Is the jack plugged in firmly on both ends?') + '</span>');
  if (Z.oil?.low) return showNotice(`<span>${tr('Oil is running low: about {x} liters left.', { x: fmt(Z.oil.tank_liters, 0) })}</span><a href="#oil">${tr('Go to tank')}</a>`);
  showNotice('');
}
const sentence = s => s ? s[0].toUpperCase() + s.slice(1) + (/[.!?]$/.test(s) ? '' : '.') : '';

const message = (id, t, good) => { const e = $('#' + id); if (!e) return; e.hidden = !t; e.className = 'msg ' + (good === true ? 'good' : good === false ? 'bad' : ''); e.textContent = t; };

// --- Charts
const NS = 'http://www.w3.org/2000/svg';
function ticks(min, max, n = 4) {
  const r = (max - min) / n, p = 10 ** Math.floor(Math.log10(r)), s = [1, 2, 2.5, 5, 10].find(f => f * p >= r) * p, out = [];
  for (let x = Math.floor(min / s) * s; x < max + s * .999; x += s) out.push(+x.toFixed(6));
  return out;
}
function timeMarks(from, to, width) {
  const hours = (to - from) / 3600, space = Math.max(2, Math.floor(width / 64)), out = [];
  const steps = [1, 2, 3, 6, 12, 24, 48, 24 * 7, 24 * 14, 24 * 30, 24 * 61, 24 * 122], s = steps.find(x => hours / x <= space) || 24 * 183;
  const d = new Date(from * 1000); d.setMinutes(0, 0, 0);
  if (s >= 24) d.setHours(0); if (s >= 24 * 30) d.setDate(1);
  while (d / 1000 < to) {
    const t = d / 1000;
    if (t >= from && (s >= 24 || d.getHours() % s === 0)) out.push([t, s >= 24 ? (s >= 24 * 30 ? date(t, { month: 'short' }) : date(t, { day: 'numeric', month: 'numeric' })) : clock(t)]);
    if (s >= 24 * 30) d.setMonth(d.getMonth() + Math.round(s / 24 / 30)); else if (s >= 24) d.setDate(d.getDate() + s / 24); else d.setHours(d.getHours() + 1);
  }
  return out;
}
const resizer = new ResizeObserver(es => es.forEach(e => e.target.draw?.()));
function chart(el, draw) { el.draw = () => el.clientWidth && draw(el.clientWidth); resizer.observe(el); el.draw(); }

function curve(el, { from, to, points, runs = [], unit = '', decimals = 1, name, band, binary }) {
  const present = points.filter(p => p[1] != null);
  if (!present.length) { el.draw = null; el.innerHTML = ('<p class="empty">' + tr('There are no values for this period yet.') + '</p>'); return; }
  chart(el, B => {
    const H = 260, l = 46, r = 14, o = 12, band = runs.length ? 16 : 0, u = 30 + band;
    let min = Math.min(...present.map(p => band ? p[2] : p[1])), max = Math.max(...present.map(p => band ? p[3] : p[1]));
    if (max - min < 1) { min -= .5; max += .5; }
    const st = binary ? [0, 1] : ticks(min, max); min = st[0]; max = st.at(-1);
    const X = t => l + (t - from) / (to - from) * (B - l - r), Y = v => o + (max - v) / (max - min) * (H - o - u);
    const parts = []; let part = null;
    for (const p of points) { if (p[1] == null) part = null; else { if (!part) parts.push(part = []); part.push(p); } }
    const width = points.length > 1 ? points[1][0] - points[0][0] : 60;
    const pf = parts.map(q => (q.length === 1 ? [q[0], [q[0][0] + width, ...q[0].slice(1)]] : q));
    const d = pf.map(q => q.map((p, i) => (i ? 'L' : 'M') + X(Math.min(p[0], to)).toFixed(1) + ' ' + Y(p[1]).toFixed(1)).join('')).join('');
    const f = band ? pf.map(q => q.map((p, i) => (i ? 'L' : 'M') + X(Math.min(p[0], to)).toFixed(1) + ' ' + Y(p[3]).toFixed(1)).join('') + q.toReversed().map(p => 'L' + X(Math.min(p[0], to)).toFixed(1) + ' ' + Y(p[2]).toFixed(1)).join('') + 'Z').join('') : '';
    const fy = H - 22 - band;
    el.innerHTML = `<svg viewBox="0 0 ${B} ${H}" height="${H}" role="img" tabindex="0" aria-label="${tr('{name}, between {min} and {max} {unit}. Use the arrow keys to read values.', { name: esc(name), min: fmt(Math.min(...present.map(p => p[1])), decimals), max: fmt(Math.max(...present.map(p => p[1])), decimals), unit: esc(unit) })}">
      ${st.map(v => `<line class="gridline" x1="${l}" x2="${B - r}" y1="${Y(v)}" y2="${Y(v)}"/><text x="${l - 8}" y="${Y(v) + 4}" text-anchor="end">${binary ? tr(['off', 'on'][v]) : fmt(v, axisDecimals(st))}</text>`).join('')}
      ${timeMarks(from, to, B - l).map(([t, s]) => X(t) > l + 12 && X(t) < B - 20 ? `<text x="${X(t)}" y="${H - 4}" text-anchor="middle">${s}</text>` : '').join('')}
      ${runs.map(x => `<rect class="run" x="${X(x.start)}" y="${fy}" width="${Math.max(1.5, X(x.end || to) - X(x.start))}" height="8" rx="2"/>`).join('')}
      ${f ? `<path class="band" d="${f}"/>` : ''}<path class="curve" d="${d}"/><g class="pointer" hidden></g></svg><div class="tip" hidden></div>`;
    const svg = $('svg', el), tip = $('.tip', el), z = $('.pointer', el); let i = present.length - 1;
    const show = n => {
      i = Math.max(0, Math.min(present.length - 1, n)); const p = present[i], x = X(p[0]);
      z.innerHTML = `<line class="crosshair" x1="${x}" x2="${x}" y1="${o}" y2="${H - u}"/><circle class="dot" cx="${x}" cy="${Y(p[1])}" r="5"/>`; z.removeAttribute('hidden');
      const lief = runs.length && runs.some(q => q.start <= p[0] + width && (q.end || to) >= p[0]);
      tip.innerHTML = `<b>${binary ? (p[1] > .98 ? tr('on') : p[1] < .02 ? tr('off') : tr('on {x} % of the time', { x: fmt(p[1] * 100, 0) })) : `${fmt(p[1], decimals)} ${esc(unit)}`}</b>${dayTime(p[0])}${band && p[3] > p[2] && !binary ? `<br>${fmt(p[2], decimals)} – ${fmt(p[3], decimals)}` : ''}${runs.length ? `<br>${tr(lief ? 'Burner on' : 'Burner off')}` : ''}`;
      tip.hidden = false; const tb = tip.offsetWidth / 2; tip.style.left = Math.max(tb, Math.min(B - tb, x)) + 'px';
    };
    const remove = () => { tip.hidden = true; z.setAttribute('hidden', ''); };
    svg.onpointermove = svg.onpointerdown = e => { const t = from + (e.clientX - svg.getBoundingClientRect().left - l) / (B - l - r) * (to - from); let b = 0; present.forEach((p, n) => { if (Math.abs(p[0] - t) < Math.abs(present[b][0] - t)) b = n; }); show(b); };
    svg.onpointerleave = remove; svg.onblur = remove; svg.onfocus = () => svg.matches(':focus-visible') && show(i);
    svg.onkeydown = e => { const s = { ArrowLeft: -1, ArrowRight: 1 }[e.key]; if (s) { e.preventDefault(); show(i + s); } };
  });
}
function bars(el, days) {
  if (!days.some(t => t.liters > 0)) { el.draw = null; el.innerHTML = ('<p class="empty">' + tr('No consumption recorded yet. The first full day appears tomorrow.') + '</p>'); return; }
  chart(el, B => {
    const H = 240, l = 40, r = 4, o = 14, u = 28, st = ticks(0, Math.max(...days.map(t => t.liters), .5)), max = st.at(-1), s = (B - l - r) / days.length, b = Math.max(1, Math.min(36, s - 2));
    const Y = v => o + (max - v) / max * (H - o - u), every = Math.ceil(days.length / Math.floor((B - l) / 58)), today = days.length - 1;
    el.innerHTML = `<svg viewBox="0 0 ${B} ${H}" height="${H}" role="img" tabindex="0" aria-label="${tr('Oil use per day in liters. Use the arrow keys to read values.')}">
      ${st.map(v => `<line class="gridline" x1="${l}" x2="${B}" y1="${Y(v)}" y2="${Y(v)}"/><text x="${l - 8}" y="${Y(v) + 4}" text-anchor="end">${fmt(v, axisDecimals(st))}</text>`).join('')}
      ${days.map((t, i) => { const x = l + i * s + (s - b) / 2, y = Y(t.liters), h = Y(0) - y, q = Math.min(4, h, b / 2); return (h > 0 ? `<path class="bar${i === today ? ' light' : ''}" d="M${x} ${Y(0)}V${y + q}q0-${q} ${q}-${q}h${b - 2 * q}q${q} 0 ${q} ${q}V${Y(0)}z"/>` : '') + ((today - i) % every === 0 ? `<text x="${Math.min(l + i * s + s / 2, B - 16)}" y="${H - 6}" text-anchor="middle">${dayShort(t.day)}</text>` : ''); }).join('')}
      </svg><div class="tip" hidden></div>`;
    const svg = $('svg', el), tip = $('.tip', el), st2 = days.map((t, i) => i); let i = today;
    const show = n => {
      i = Math.max(0, Math.min(today, n)); const t = days[i], x = l + i * s + s / 2;
      tip.innerHTML = `<b>${fmt(t.liters, 1)} L</b>${i === today ? tr('today so far') : dayLong(t.day)}<br>${tr('{h} h runtime, {n} starts', { h: fmt(t.minutes / 60, 1), n: fmt(t.starts, 0) })}${t.outdoor != null ? `<br>${tr('{x} °C outdoors on average', { x: fmt(t.outdoor, 1) })}` : ''}`;
      tip.hidden = false; const tb = tip.offsetWidth / 2; tip.style.left = Math.max(tb, Math.min(B - tb, x)) + 'px';
    };
    const remove = () => tip.hidden = true;
    svg.onpointermove = svg.onpointerdown = e => { const n = Math.floor((e.clientX - svg.getBoundingClientRect().left - l) / s); st2[n] != null ? show(n) : remove(); };
    svg.onpointerleave = remove; svg.onblur = remove; svg.onfocus = () => svg.matches(':focus-visible') && show(i);
    svg.onkeydown = e => { const d = { ArrowLeft: -1, ArrowRight: 1 }[e.key]; if (d) { e.preventDefault(); show(i + d); } };
  });
}
const dayDate = s => new Date(s + 'T12:00:00');
const dayShort = s => dayDate(s).toLocaleDateString(LOCALE, { day: 'numeric', month: 'numeric' });
const dayLong = s => dayDate(s).toLocaleDateString(LOCALE, { weekday: 'short', day: 'numeric', month: 'long' });

// --- Pages
const PUMPS = ['boiler_pump', 'circulation_pump', 'hot_water_heating', 'fan', 'ignition', 'oil_preheater'];
const tile = (id, name) => `<div class="value" data-k="${id}"><span>${name}</span><b>–</b><small>&nbsp;</small></div>`;

const S = {};
S.overview = m => {
  if (!Z.mode) return S.welcome(m);
  m.innerHTML = `
  <section class="hero" aria-label="${tr('Boiler')}"><div><h1 id="headline"></h1><p class="sub" id="subline"></p><p class="big"><span id="boiler">–</span><small>°C</small></p><p class="sub" id="soll"></p></div>
    <div class="picture" id="picture"><svg viewBox="0 0 40 100" role="img" aria-label="${tr('Flame above an oil drop')}"><g class="flicker"><path class="ember" d="M21 0C25 11 37 17 37 31A17 16.500 0 0 1 3 31C3 23 8 19 10.500 11C14 14 16 16 16.500 20C20 14 22 8 21 0Z"/><path class="core" d="M20.500 23C23 29 28.500 31 28.500 38A8.500 8.500 0 0 1 11.500 38C11.500 32 18 30 20.500 23Z"/></g>
      <clipPath id="tr"><path d="M20 53C26 63 36 71 36 82A16 16 0 0 1 4 82C4 71 14 63 20 53Z"/></clipPath><g clip-path="url(#tr)"><rect class="barrel" y="50" width="40" height="50"/><rect class="fill" id="fill" y="53" width="40" height="50"/></g></svg>
      <dl><div><dt>${tr('Burned today')}</dt><dd id="h-today">–</dd></div><div><dt id="h-tankLabel">${tr('In the tank')}</dt><dd id="h-tank">–</dd></div></dl></div></section>
  <section class="tiles" aria-label="${tr('Temperatures')}">${tile('hot_water_temperature', tr('Hot water'))}${tile('outdoor_temperature', tr('Outdoors'))}${tile('exhaust_temperature', tr('Exhaust'))}${tile('flow_target_circuit_1', tr('Flow target'))}</section>
  <section class="card"><div class="cardhead"><h2>${tr('Boiler over the last 24 hours')}</h2><a href="#history">${tr('All history')}</a></div><div class="chart" id="d-boiler"></div><p class="legend"><span><i></i>${tr('Boiler temperature')}</span><span><i class="o"></i>${tr('Burner on')}</span></p></section>
  <div class="two"><section class="card"><div class="cardhead"><h2>${tr('Oil use over two weeks')}</h2><a href="#oil">${tr('More')}</a></div><div class="chart" id="d-oil"></div></section>
  <section class="card"><h2>${tr('Running right now')}</h2><ul class="states" id="pumps"></ul><h3 style="margin:26px 0 6px">${tr('Latest events')}</h3><ul class="list" id="events"></ul></section></div>`;
  const update = () => {
    const on = w('burner')?.value, k = numValue('boiler_temperature'), since = Date.now() / 1000 + clockOffset - Z.burner_since, v = Z.connection.state;
    $('#picture').classList.toggle('on', on === true);
    $('#headline').textContent = on === true ? tr('The burner is running') : on === false ? tr('The burner is idle') : v === 'connecting' ? tr('Connecting to the device') : tr('No values right now');
    $('#subline').textContent = on == null ? sentence(trServer(Z.connection.text)) : tr('for {x}', { x: duration(since) });
    $('#boiler').textContent = fmt(k, 1); $('#soll').textContent = numValue('boiler_target_temperature') != null ? tr('Boiler temperature, target {x} °C', { x: fmt(numValue('boiler_target_temperature'), 0) }) : tr('Boiler temperature');
    const o = Z.oil; $('#h-today').textContent = `${fmt(o?.today, 1)} L`;
    const t = o?.tank_liters, gr = o?.tank_size, full = t != null && gr ? Math.min(1, t / gr) : null;
    $('#h-tankLabel').textContent = t != null ? tr('In the tank') : tr('Runtime today'); $('#h-tank').textContent = t != null ? `${fmt(t, 0)} L` : `${fmt((o?.today_minutes || 0) / 60, 1)} h`;
    $('#fill').setAttribute('y', 53 + 45 * (1 - (full ?? 1)));
    for (const c of $$('.value', m)) { const x = w(c.dataset.k); $('b', c).textContent = x?.value == null ? '–' : `${fmt(x.value, x.decimals)} °C`; }
    const ws = numValue('hot_water_target_temperature'), rs = numValue('room_target_circuit_1');
    $('[data-k=hot_water_temperature] small').textContent = ws != null ? tr('Target {x} °C', { x: fmt(ws, 0) }) : '\u00a0'; $('[data-k=flow_target_circuit_1] small').textContent = rs != null ? tr('Room target {x} °C', { x: fmt(rs, 1, 0) }) : '\u00a0';
    $('[data-k=exhaust_temperature] small').textContent = w('fan')?.value == null ? '\u00a0' : w('fan').value ? tr('Fan is running') : tr('Fan is off');
    $('#pumps').innerHTML = PUMPS.filter(k => w(k)).map(k => `<li class="${w(k).value ? 'on' : ''}">${esc(tr(w(k).name))}<span class="muted" style="color:inherit">${w(k).value == null ? '?' : tr(w(k).value ? 'on' : 'off')}</span></li>`).join('') || ('<li>' + tr('No data') + '</li>');
  };
  const load = async () => {
    const [v, l, t, e] = await Promise.all([api('history?key=boiler_temperature&hours=24&n=288'), api('burner-runs?hours=24'), api('days?n=14'), api('events')]);
    if (!$('#d-boiler')) return;
    curve($('#d-boiler'), { ...v, runs: l, unit: '°C', name: tr('Boiler temperature') }); bars($('#d-oil'), t);
    $('#events').innerHTML = e.slice(0, 5).map(x => `<li><span>${esc(trServer(x.text))}</span><time>${dayTime(x.time)}</time></li>`).join('') || ('<li class="muted">' + tr('Nothing yet') + '</li>');
  };
  update(); load().catch(e => toast(e.message));
  const u = setInterval(() => load().catch(() => { }), 60000);
  return { update, end: () => clearInterval(u) };
};

S.welcome = m => {
  m.innerHTML = `<section class="hero greeting" style="grid-template-columns:minmax(0,1fr)"><h1>${tr('Good to have you here')}</h1><p class="sub" style="max-width:56ch">${tr('Brenner:IO shows you live what your oil boiler is doing. Set up your device, or have a look around with made-up values first.')}</p><div class="buttons"><a class="button" href="#setup">${tr('Set up device')}</a><button class="soft" id="demo">${tr('View demo')}</button></div></section>`;
  $('#demo').onclick = async e => { e.target.disabled = true; try { await api('mode', { mode: 'demo' }); } catch (x) { toast(x.message); e.target.disabled = false; } };
  return {};
};

const RANGES = [[24, '24 h'], [72, tr('3 days')], [168, tr('7 days')], [720, tr('30 days')], [8760, tr('1 year')]];
const view = { key: 'boiler_temperature', hours: 24, days: 30 };
S.history = m => {
  if (!Z.mode) return S.welcome(m);
  m.innerHTML = `<h1>${tr('History')}</h1><section class="card"><div class="cardhead"><label style="flex:1 1 240px;max-width:380px">${tr('Value')}<select id="key"></select></label><div class="options" id="time" role="group" aria-label="${tr('Period')}">${RANGES.map(([h, t]) => `<button data-h="${h}">${t}</button>`).join('')}</div></div>
  <div class="chart" id="d"></div><p class="legend" id="leg"></p><details id="tab"><summary>${tr('As a table')}</summary><div class="scroll"></div></details></section>
  <section class="card"><h2>${tr('Burner runs over the last 24 hours')}</h2><div class="scroll" id="runs"></div></section>`;
  let opt = '';
  const fillSelect = () => {
    const ws = Object.entries(Z.values).filter(([, x]) => x.kind !== 'text').sort((a, b) => (a[1].kind === 'binary') - (b[1].kind === 'binary') || tr(a[1].name).localeCompare(tr(b[1].name), LOCALE));
    const h = ws.map(([k, x]) => `<option value="${k}">${esc(tr(x.name))}</option>`).join('');
    if (h && h !== opt) { opt = h; $('#key').innerHTML = h; if (!w(view.key)) view.key = ws[0][0]; $('#key').value = view.key; load(); }
  };
  const load = async () => {
    const x = w(view.key); if (!x) return;
    $$('#time button').forEach(b => b.setAttribute('aria-pressed', +b.dataset.h === view.hours));
    try {
      const withRuns = view.hours <= 168 && x.kind === 'number' && /temperature|flow|flame/.test(view.key), n = Math.min(480, Math.max(120, Math.round(innerWidth / 3)));
      const [v, l, l1] = await Promise.all([api(`history?key=${view.key}&hours=${view.hours}&n=${n}`), withRuns ? api(`burner-runs?hours=${view.hours}`) : [], api('burner-runs?hours=24')]);
      if (!$('#d')) return;
      curve($('#d'), { ...v, runs: l, unit: x.unit || '', decimals: x.decimals || 0, name: tr(x.name), band: view.hours > 24 && x.kind === 'number', binary: x.kind === 'binary' });
      $('#leg').innerHTML = `<span><i></i>${esc(tr(x.name))}</span>${l.length ? ('<span><i class="o"></i>' + tr('Burner on') + '</span>') : ''}${view.hours > 24 && x.kind === 'number' ? ('<span>' + tr('Band: lowest to highest value') + '</span>') : ''}`;
      const p = v.points.filter(q => q[1] != null).toReversed().slice(0, 300);
      $('#tab .scroll').innerHTML = `<table><thead><tr><th>${tr('Time')}</th><th class="r">${esc(tr(x.name))}</th></tr></thead><tbody>${p.map(q => `<tr><td>${dayTime(q[0])}</td><td class="r">${x.kind === 'binary' ? tr('on {x} % of the time', { x: fmt(q[1] * 100, 0) }) : fmt(q[1], x.decimals || 0) + ' ' + esc(x.unit || '')}</td></tr>`).join('')}</tbody></table>`;
      $('#runs').innerHTML = l1.length ? `<table><thead><tr><th>Start</th><th>${tr('End</th><th class="r">Duration')}</th></tr></thead><tbody>${l1.toReversed().map(q => `<tr><td>${dayTime(q.start)}</td><td>${q.end ? clock(q.end) : tr('still running')}</td><td class="r">${fmt(((q.end || Date.now() / 1000 + clockOffset) - q.start) / 60, 0)} min</td></tr>`).join('')}</tbody></table>` : ('<p class="muted">' + tr('Over the last 24 hours the burner did not run or was not connected.') + '</p>');
    } catch (e) { toast(e.message); }
  };
  $('#key').onchange = e => { view.key = e.target.value; load(); };
  $('#time').onclick = e => { const h = e.target.dataset.h; if (h) { view.hours = +h; load(); } };
  fillSelect(); const u = setInterval(load, 120000);
  return { update: fillSelect, end: () => clearInterval(u) };
};

S.oil = m => {
  if (!Z.mode) return S.welcome(m);
  m.innerHTML = `<h1>${tr('Oil')}</h1><section class="tiles"><div class="value"><span>${tr('Today')}</span><b id="o1"></b><small id="o1s"></small></div><div class="value"><span>${tr('This month')}</span><b id="o2"></b><small id="o2s"></small></div><div class="value"><span>${tr('Per day')}</span><b id="o3"></b><small id="o3s"></small></div><div class="value"><span>${tr('In the tank')}</span><b id="o4"></b><small id="o4s"></small></div></section>
  <section class="card"><div class="cardhead"><h2>${tr('Use per day')}</h2><div class="options" id="n" role="group" aria-label="${tr('Period')}">${[[14, tr('14 days')], [30, tr('30 days')], [90, tr('90 days')], [365, tr('1 year')]].map(([n, t]) => `<button data-n="${n}">${t}</button>`).join('')}</div></div><div class="chart" id="d"></div>
  <details><summary>${tr('As a table')}</summary><div class="scroll" id="tab"></div><p style="margin-top:12px"><a href="api/days.csv?lang=${LANG}" download>${tr('Download all days as CSV')}</a></p></details>
  <p class="muted" style="margin-top:14px;max-width:70ch">${tr('Consumption is an estimate: burner runtime times oil flow rate (')}<span id="ds"></span> ${tr('liters per hour). It gets more accurate with the value from your service report, or once you have read the tank level twice.')}</p></section>
  <section class="card" id="market"></section>
  <div class="two"><section class="card"><h2>${tr('Record tank level')}</h2><form id="f"><div class="options" role="group" aria-label="${tr('Kind')}" style="width:fit-content"><button type="button" data-a="refuel" aria-pressed="true">${tr('Delivery')}</button><button type="button" data-a="reading" aria-pressed="false">${tr('Reading')}</button></div>
    <div class="fields"><label class="refuelOnly">${tr('Liters delivered')}<input id="amount" inputmode="decimal" autocomplete="off"></label><label class="refuelOnly">${tr('Price per liter in euros')}<input id="price" inputmode="decimal" autocomplete="off"></label><label><span id="levelLabel">${tr('In the tank afterwards, in liters')}</span><input id="level" inputmode="decimal" autocomplete="off"><small id="levelHint">${tr('Leave empty if the level was already correct before.')}</small></label></div><div class="buttons"><button>${tr('Save')}</button></div></form></section>
  <section class="card"><h2>${tr('Previous entries')}</h2><ul class="list" id="tank_list"></ul></section></div>`;
  let kind = 'refuel', lastMarket = '';
  const market = async () => {
    const { enabled: on, market: p } = await api('market-price'), el = $('#market'); if (!el) return;
    const o = Z.oil, marketKey = JSON.stringify([on, p?.fetched_at, p?.error, Math.round(o?.tank_liters / 10)]); if (marketKey === lastMarket) return; lastMarket = marketKey;
    const toggle = async (b, x) => { b.disabled = true; try { await api('settings', { market_price_enabled: x }); lastMarket = ''; for (let i = 0; i < 12; i++) { await market(); if (!x || !$('#m-sleep')) break; await new Promise(q => setTimeout(q, 1000)); } } catch (e) { toast(e.message); b.disabled = false; } };
    const source = '<a href="https://www.heizoel24.de/heizoelpreise" target="_blank" rel="noopener">HeizOel24</a>';
    if (!on) { el.innerHTML = `<h2>${tr('Heating oil price')}</h2><p class="muted" style="margin:8px 0 14px;max-width:70ch">${tr('Brenner:IO can fetch the average price in Germany from {source} once a day. You then see what filling up costs right now and whether the price is high or low. Only the request itself is sent, none of your data.', { source: source })}</p><button id="m-on">${tr('Enable daily price')}</button>`; $('#m-on').onclick = e => toggle(e.target, true); return; }
    const off = ('<button class="small soft" id="m-off">' + tr('Turn off') + '</button>');
    if (!p?.price) { el.innerHTML = `<div class="cardhead"><h2>${tr('Heating oil price')}</h2>${off}</div><p class="muted" ${p?.error ? '' : 'id="m-sleep"'}>${p?.error ? esc(sentence(trServer(p.error))) + (' ' + tr('The next attempt is in three hours.')) : tr('Fetching …')}</p>`; $('#m-off').onclick = e => toggle(e.target, false); return; }
    const v = p.history, ps = v.map(x => x[1]), t0 = v.at(-1)[0] - 30 * 86400, before = v.findLast(x => x[0] <= t0), diff = before ? (p.price / before[1] - 1) * 100 : null;
    const cheaper = ps.filter(x => x < p.price).length / ps.length, headline = ps.length < 90 ? '' : cheaper < .25 ? tr('low compared to the past year') : cheaper > .75 ? tr('high compared to the past year') : tr('average compared to the past year');
    // Oil tanks are filled to 95 % at most
    const space = o?.tank_liters != null && o.tank_size ? Math.max(0, o.tank_size * .95 - o.tank_liters) : null;
    el.innerHTML = `<div class="cardhead"><h2>${tr('Heating oil price')}</h2>${off}</div><section class="tiles" style="margin-bottom:18px"><div class="value"><span>${tr('Today, per liter')}</span><b>${fmt(p.price, 2)} €</b><small>${headline}</small></div><div class="value"><span>${tr('Over 30 days')}</span><b>${diff == null ? '–' : `${diff > 0 ? '+' : ''}${fmt(diff, 1)} %`}</b><small>${before ? tr('{x} € back then', { x: fmt(before[1], 2) }) : ''}</small></div><div class="value"><span>${tr('Filling up')}</span><b>${space ? euro(Math.round(space * p.price)).replace(/,00/, '') : '–'}</b><small>${space ? tr('about {x} L up to 95 %', { x: fmt(space, 0) }) : tr('tank size or level is missing')}</small></div><div class="value"><span>${tr('Oil in your tank')}</span><b>${o?.price ? fmt(o.price, 2) + ' €' : '–'}</b><small>${tr('used for the cost figures')}</small></div></section><h3>${tr('Euros per 100 liters, last twelve months')}</h3><div class="chart" id="m-d"></div><p class="muted" style="margin-top:12px;max-width:70ch">${tr('Average for Germany from {source}, fetched {time}.', { source: source, time: dayTime(p.fetched_at) })} ${tr('Your actual quote depends on location and quantity.')}${p.error ? ` ⚠ ${esc(sentence(trServer(p.error)))} ${tr('You are seeing the last known price.')}` : ''}</p>`;
    $('#m-off').onclick = e => toggle(e.target, false);
    $('#price').placeholder = tr('average today: {x}', { x: fmt(p.price, 2) });
    curve($('#m-d'), { from: v[0][0], to: v.at(-1)[0], points: v.map(x => [x[0], x[1] * 100, x[1] * 100, x[1] * 100]), unit: tr('€ per 100 L'), decimals: 1, name: tr('Heating oil price per 100 liters') });
  };
  const update = () => {
    const o = Z.oil; if (!o) return;
    $('#o1').textContent = `${fmt(o.today, 1)} L`; $('#o1s').textContent = tr('{h} h, {n} starts', { h: fmt(o.today_minutes / 60, 1), n: fmt(o.today_starts, 0) });
    $('#o2').textContent = `${fmt(o.month, 0)} L`; $('#o2s').textContent = o.price ? tr('about {x}', { x: euro(o.month_cost) }) : '';
    $('#o3').textContent = o.average_days ? `${fmt(o.average, 1)} L` : '–'; $('#o3s').textContent = o.average_days ? tr(o.average_days === 1 ? 'average of 1 day' : 'average of {n} days', { n: o.average_days }) : tr('from the second full day');
    $('#o4').textContent = o.tank_liters == null ? '–' : `${fmt(o.tank_liters, 0)} L`; $('#o4s').textContent = o.tank_liters == null ? tr('nothing recorded yet') : o.days_left != null ? tr('lasts about {n} days', { n: fmt(o.days_left, 0) }) : '';
    $('#ds').textContent = fmt(o.flow_rate, 2, 0);
  };
  const load = async () => {
    $$('#n button').forEach(b => b.setAttribute('aria-pressed', +b.dataset.n === view.days));
    const [t, k] = await Promise.all([api('days?n=' + view.days), api('tank')]); if (!$('#tank_list')) return;
    market().catch(() => { }); bars($('#d'), t);
    $('#tab').innerHTML = `<table><thead><tr><th>${tr('Day</th><th class="r">Liters</th><th class="r">Runtime')}</th><th class="r">Starts</th></tr></thead><tbody>${t.toReversed().filter(x => x.has_data).map(x => `<tr><td>${dayLong(x.day)}</td><td class="r">${fmt(x.liters, 1)}</td><td class="r">${fmt(x.minutes / 60, 1)} h</td><td class="r">${fmt(x.starts, 0)}</td></tr>`).join('')}</tbody></table>`;
    $('#tank_list').innerHTML = k.toReversed().map(x => `<li><span><b>${x.kind === 'refuel' ? tr('{x} L delivered', { x: fmt(x.amount, 0) }) : tr('{x} L read', { x: fmt(x.level, 0) })}</b><br><span class="muted">${date(x.time, { day: 'numeric', month: 'long', year: 'numeric' })}${x.price ? `, ${euro(x.amount * x.price)} (${fmt(x.price, 2)} €/L)` : ''}${x.kind === 'refuel' ? tr(', then {x} L', { x: fmt(x.level, 0) }) : ''}</span>${x.rate ? `<br>${tr('This results in {x} L/h.', { x: fmt(x.rate, 2) })} <button class="small soft" data-rate="${x.rate}">${tr('Apply')}</button>` : ''}</span><button class="small soft" data-remove="${x.id}" aria-label="${tr('Delete entry from {x}', { x: date(x.time) })}">${tr('Delete')}</button></li>`).join('') || ('<li class="muted">' + tr('Enter how much oil is in the tank right now. Brenner:IO keeps count from then on.') + '</li>');
  };
  const reload = () => load().catch(e => toast(e.message));
  $('#n').onclick = e => { if (e.target.dataset.n) { view.days = +e.target.dataset.n; reload(); } };
  $('#f').onclick = e => { const a = e.target.dataset.a; if (!a) return; kind = a; $$('#f [data-a]').forEach(b => b.setAttribute('aria-pressed', b.dataset.a === a)); $$('.refuelOnly').forEach(x => x.hidden = a !== 'refuel'); $('#levelLabel').textContent = a === 'refuel' ? tr('In the tank afterwards, in liters') : tr('In the tank, in liters'); $('#levelHint').textContent = a === 'refuel' ? tr('Leave empty if the level was already correct before.') : tr('After the second reading, Brenner:IO knows the actual flow rate.'); };
  $('#f').onsubmit = async e => {
    e.preventDefault();
    if ([$('#amount'), $('#level')].some(x => Number.isNaN(parseInput(x.value))) || Number.isNaN(parseInput($('#price').value, true))) return toast(tr('Please enter numbers only'));
    if (kind === 'reading' && !$('#level').value.trim()) return toast(tr('Please enter the level you read'));
    try { await api('tank', { kind, amount: parseInput($('#amount').value) || 0, price: parseInput($('#price').value, true) || 0, level: parseInput($('#level').value) || 0 }); $('#f').reset(); toast(tr('Saved')); await load(); } catch (x) { toast(x.message); }
  };
  $('#tank_list').onclick = async e => {
    const { remove, rate } = e.target.dataset;
    try {
      if (rate) { await api('settings', { flow_rate: +rate }); toast(tr('Flow rate applied')); reload(); }
      if (remove) { if (e.target.dataset.confirm) { await api('tank/' + remove, {}, 'DELETE'); toast(tr('Deleted')); reload(); } else { e.target.dataset.confirm = 1; e.target.textContent = tr('Really?'); } }
    } catch (x) { toast(x.message); }
  };
  update(); reload(); const u = setInterval(reload, 120000);
  return { update, end: () => clearInterval(u) };
};

S.values = m => {
  if (!Z.mode) return S.welcome(m);
  m.innerHTML = `<h1>${tr('All values')}</h1><section class="card"><div class="scroll" style="max-height:none"><table><thead><tr><th>Name</th><th class="r">${tr('Value</th><th class="r">Changed')}</th></tr></thead><tbody id="t"></tbody></table></div></section><section class="card"><h2>${tr('Log')}</h2><ul class="list" id="events"></ul></section>${Z.mode === 'device' ? `<section class="card" id="device-log"><h2>${tr('Device log')}</h2><p class="muted">${tr('What the device itself reports, live. Useful when values are missing.')}</p><div class="buttons" style="margin-top:16px"><button class="soft" id="b-log">${tr('Show log')}</button><button class="soft" id="b-log-save" hidden>${tr('Save as file')}</button></div><p class="msg" id="log-m" hidden style="margin-top:14px"></p><pre class="log" id="dev-log" tabindex="0" hidden style="margin-top:16px;height:420px"></pre></section>` : ''}`;
  let log = null;
  if ($('#device-log')) {
    const l = $('#dev-log'), b = $('#b-log');
    const stop = () => { log?.close(); log = null; b.textContent = tr('Show log'); };
    b.onclick = () => {
      if (log) return stop();
      l.textContent = ''; l.hidden = false; $('#b-log-save').hidden = false; b.textContent = tr('Stop'); message('log-m', tr('Connecting to the device …'));
      log = new EventSource('api/device/log');
      log.onmessage = e => {
        $('#log-m').hidden = true;
        const atBottom = l.scrollTop + l.clientHeight > l.scrollHeight - 40;
        for (const { time, text } of JSON.parse(e.data) || []) {
          const line = document.createElement('span'), d = new Date(time); line.className = text.startsWith('[E]') ? 'error' : text.startsWith('[W]') ? 'warning' : '';
          line.textContent = `${d.toLocaleTimeString('de-DE')}.${String(d.getMilliseconds()).padStart(3, '0')} ${text}\n`; l.append(line);
        }
        while (l.childElementCount > 3000) l.firstChild.remove();
        if (atBottom) l.scrollTop = l.scrollHeight;
      };
      log.addEventListener('end', e => { stop(); message('log-m', sentence(trServer(JSON.parse(e.data))), false); });
      log.onerror = () => { stop(); message('log-m', tr('Lost connection to the server.'), false); };
    };
    $('#b-log-save').onclick = () => { const a = Object.assign(document.createElement('a'), { download: 'brennerio-log.txt', href: URL.createObjectURL(new Blob([l.textContent], { type: 'text/plain' })) }); a.click(); setTimeout(() => URL.revokeObjectURL(a.href), 1000); };
  }
  const update = () => {
    $('#t').innerHTML = Object.values(Z.values).sort((a, b) => tr(a.name).localeCompare(tr(b.name), LOCALE)).map(x => `<tr><td>${esc(tr(x.name))}</td><td class="r"><b style="font-weight:600">${x.value == null ? '–' : x.kind === 'binary' ? tr(x.value ? 'on' : 'off') : x.kind === 'number' ? `${fmt(x.value, x.decimals)} ${esc(x.unit || '')}` : esc(trServer(x.value))}</b></td><td class="r muted">${x.time ? dayTime(x.time) : ''}</td></tr>`).join('') || ('<tr><td class="muted">' + tr('No values yet') + '</td></tr>');
  };
  update(); api('events').then(e => { if ($('#events')) $('#events').innerHTML = e.map(x => `<li><span>${esc(trServer(x.text))}</span><time>${dayTime(x.time)}</time></li>`).join('') || ('<li class="muted">' + tr('Nothing yet') + '</li>'); }).catch(() => { });
  return { update, end: () => log?.close() };
};

let usbRunning = false;
S.setup = m => {
  let E, F, log = null, gone = false, stopUSB = null;
  m.innerHTML = ('<p class="load">' + tr('Loading …') + '</p>');
  const field = (id, name, value, hint = '', extra = '') => `<label>${name}<input id="${id}" value="${esc(value)}" autocomplete="off" ${extra}>${hint ? `<small>${hint}</small>` : ''}</label>`;
  const fmtInput = x => x ? LANG === 'de' ? String(x).replace('.', ',') : String(x) : '';
  const busy = async (button, id, f) => { button.disabled = true; message(id, tr('One moment …')); try { await f(); } catch (x) { message(id, x.message, false); } finally { button.disabled = false; fwStatus(); } };

  function render() {
    const f = F.options, s = F.status, present = Z.mode === 'device';
    m.innerHTML = `<h1>${tr('Setup')}</h1>
    <section class="card step"><i>1</i><div><div><h2>${tr('Put the firmware on the device')}</h2><p class="muted" style="margin-top:8px">${tr('Only once, while the device is not yet connected to the boiler. If you have already flashed it with ESPHome, continue with step 2.')}</p></div>
      <form id="fw"><div class="fields">${field('f-display', 'Name in Home Assistant', f.display_name)}${field('f-name', tr('Name on the network'), f.name, tr('Lowercase letters, digits, hyphens'))}${field('f-ip', tr('Static IP address'), f.static_ip, tr('Leave empty to get one from the router'), 'inputmode="decimal" placeholder="192.168.1.50"')}<label class="withIP">Gateway<input id="f-gw" value="${esc(f.gateway)}" placeholder="192.168.1.1" autocomplete="off"><small>${tr('Usually the address of your router')}</small></label><label class="withIP">${tr('Netmask')}<input id="f-netmask" value="${esc(f.netmask)}" autocomplete="off"></label></div>
      <label class="check"><input type="checkbox" id="f-sim" ${f.simulation ? 'checked' : ''}><span>${tr('Test with made-up values')}<br><small>${tr('The device simulates a boiler for itself. This lets you check network and display before anything is connected.')}</small></span></label>
      <details><summary>${tr('More options')}</summary><div class="fields" style="margin-top:12px">${field('f-key', tr('API key'), f.api_key, tr('Used by this web interface and Home Assistant to connect'), 'class="mono" spellcheck="false"')}${field('f-ota', tr('Password for updates'), f.ota_password, '', 'class="mono" spellcheck="false"')}</div>
        <label class="check" style="margin-top:16px"><input type="checkbox" id="f-inv" ${f.inverted ? 'checked' : ''}><span>${tr('Invert signal')}<br><small>${tr('Only try this if the device receives nothing from the boiler')}</small></span></label>
        <label class="check" style="margin-top:12px"><input type="checkbox" id="f-tel" ${f.log_telegrams ? 'checked' : ''}><span>${tr('Log every telegram')}<br><small>${tr('For troubleshooting')}</small></span></label></details>
      <div class="buttons">${s.available ? ('<button id="b-build">' + tr('Build firmware') + '</button>') : ''}<button type="button" class="${s.available ? 'soft' : ''}" id="b-yaml">${tr('Download configuration')}</button><button type="button" class="soft" id="b-cancel" hidden>${tr('Cancel')}</button></div></form>
      <p class="msg" id="fw-m" hidden></p><pre class="log" id="fw-log" tabindex="0" aria-label="${tr('Output')}" hidden></pre>
      <div id="fw-done" hidden><h3>${tr('Get it onto the device')}</h3><p class="muted" style="margin:6px 0 14px">${tr('Connect the device to this computer via USB, and plug in the network cable as well. Flashing, finding its address and connecting then happen in one go.')}</p>
        <p class="msg" id="usb-no" hidden></p><div class="buttons" style="margin-top:0"><button type="button" id="b-usb">${tr('Flash via USB')}</button><button type="button" class="soft" id="b-ota">${tr('Flash over the network')}</button><button type="button" class="soft" id="b-dryRun">${tr('Dry run without a device')}</button></div><p class="muted" style="margin-top:10px">${tr('Flashing over the network works once Brenner:IO has been on the device before and the update password is unchanged.')}</p>
        <details><summary>${tr('Flash the file yourself')}</summary><p class="muted" style="margin:10px 0 14px">${tr('For example with')} <a href="https://web.esphome.io" target="_blank" rel="noopener">web.esphome.io</a>. ${tr('Choose “Connect” there, then “Install”.')}</p><a class="button soft" id="b-file" href="api/firmware/file" download>${tr('Download firmware')}</a></details></div>
      <div id="usb" hidden><ol class="steps" id="usb-a"></ol><p class="msg" id="usb-m" hidden aria-live="polite"></p><div class="buttons" id="usb-k"></div><details><summary>${tr('Device output')}</summary><pre class="log" id="usb-log" tabindex="0"></pre></details></div>
      ${s.available ? '' : ('<p class="muted">' + tr('This container is the slim variant without ESPHome. Use the configuration in your own ESPHome, or switch to the “full” variant in compose.yaml.') + '</p>')}</div></section>
    <section class="card step ${present ? 'done' : ''}"><i>2</i><div><div><h2>${tr('Connect to the device')}</h2><p class="muted" style="margin-top:8px">${tr('You find the IP address in your router. It is best to assign the device a fixed address there.')}</p></div>
      <form id="ge"><div class="fields">${field('g-host', tr('IP address of the device'), E.host || f.static_ip, '', 'placeholder="192.168.1.50" required')}${field('g-key', tr('API key'), '', E.api_key_set ? tr('Saved. Only fill this in if it has changed.') : tr('Leave empty if the firmware is from step 1. Otherwise take it from your secrets.yaml.'), 'class="mono" spellcheck="false"')}</div><div class="buttons"><button>${tr('Connect')}</button><button type="button" class="soft" id="b-test">${tr('Only test')}</button><button type="button" class="soft" id="b-ip">${tr('Get address via USB')}</button></div></form>
      <p class="msg" id="ge-m" hidden></p><p class="muted" id="ge-s"></p></div></section>
    <section class="card step"><i>3</i><div><div><h2>${tr('Oil and tank')}</h2><p class="muted" style="margin-top:8px">${tr('You find the flow rate in the report of your last service or inspection: kilograms per hour divided by 0.84.')}</p></div>
      <form id="oil_form"><div class="fields">${field('o-ds', tr('Flow rate in liters per hour'), fmtInput(E.flow_rate), '', 'inputmode="decimal"')}${field('o-pr', tr('Oil price paid, in euros per liter'), fmtInput(E.price), tr('With every delivery, Brenner:IO blends the new price with what is left in the tank'), 'inputmode="decimal"')}${field('o-ta', tr('Tank size in liters'), fmtInput(E.tank), tr('Leave empty if unknown'), 'inputmode="decimal"')}${field('o-wa', tr('Warn below, in liters'), fmtInput(E.low_oil_limit), tr('Leave empty for no warning'), 'inputmode="decimal"')}</div><div class="buttons"><button>${tr('Save changes')}</button></div></form><p class="msg" id="oil_form-m" hidden></p></div></section>
    <section class="card step" id="ha"><i>4</i><div><div><h2>${tr('Connect to Home Assistant')}</h2><p class="muted" style="margin-top:8px">${tr('Optional. Brenner:IO also works entirely without Home Assistant.')}</p></div>
      <h3>${tr('With a ready-made dashboard')}</h3><p class="muted">${tr('The Brenner:IO integration collects all values from here and adds a ready-made dashboard to the Home Assistant sidebar.')} <a href="https://github.com/MarcelSchindel/brenner-io/blob/main/custom_components/brennerio/README${LANG === 'de' ? '.de' : ''}.md" target="_blank" rel="noopener">${tr('Instructions')}</a></p>
      <p class="msg" id="int-orts" hidden>${tr('You opened Brenner:IO via localhost. Home Assistant needs the address of this computer on your home network, and under WSL Brenner:IO is usually not reachable from outside. The container is best run on your server.')}</p>
      <p class="msg good" id="int-connected" hidden>${tr('Connected. Home Assistant is fetching the values, there is nothing left to do here.')}</p>
      <ol class="todo" id="int-todo">
        <li><h4>${tr('Install the integration')}</h4><p class="muted">${tr('The button opens Brenner:IO in the Marketplace of Home Assistant. Choose “Install” there and restart Home Assistant if it asks for it. The first time, the Marketplace wants to be connected to a GitHub account.')}</p>
          <div class="buttons"><a class="button" href="https://my.home-assistant.io/redirect/hacs_repository/?owner=MarcelSchindel&repository=brenner-io&category=integration" target="_blank" rel="noopener">${tr('Open in the Marketplace')}</a></div>
          <details><summary>${tr('The button does not work?')}</summary><p class="muted" style="margin:10px 0">${tr('In Home Assistant, open Settings, Marketplace, “Add from link” and paste this address. Before version 2026.11: HACS, menu at the top right, “Custom repositories”, type “Integration”.')}</p><div class="fields copyfields" id="int-repo"></div></details></li>
        <li><h4>${tr('Connect')}</h4><p class="muted">${tr('The button starts the setup in Home Assistant. Enter these two details there:')}</p><div id="int-here"></div>
          <div class="buttons"><a class="button" href="https://my.home-assistant.io/redirect/config_flow_start/?domain=brennerio" target="_blank" rel="noopener">${tr('Set up in Home Assistant')}</a></div></li>
      </ol>
      <details id="int-access" hidden><summary>${tr('Address and access key')}</summary></details>
      <div id="int-details"><div class="fields copyfields" id="int-showCopy"></div><div class="buttons" style="margin-top:14px"><button type="button" class="soft" id="int-update">${tr('Renew key')}</button></div></div>
      <details style="margin-top:20px"${E.mqtt.enabled ? ' open' : ''}><summary>${tr('Without the integration: ESPHome and MQTT')}</summary><div style="display:grid;gap:14px;margin-top:16px">
      <h3>${tr('Boiler readings')}</h3><p class="muted">${tr('Home Assistant gets these directly from the device. The button opens “Add ESPHome” there, then enter these details:')}</p>
      <div class="fields copyfields" id="ha-showCopy"></div><div class="buttons"><a class="button" href="https://my.home-assistant.io/redirect/config_flow_start/?domain=esphome" target="_blank" rel="noopener">${tr('Add to Home Assistant')}</a></div>
      <h3 style="margin-top:20px">${tr('Tank level, days left and cost')}</h3><p class="muted">${tr('Only Brenner:IO knows these and sends them via MQTT. The device “Brenner:IO” then shows up in Home Assistant by itself. You need the “Mosquitto broker” app there and a user: Settings, People, Users, add one, for example “brennerio”, without administrator rights.')}</p>
      <form id="mq"><div class="fields">${field('q-addr', tr('Address of Home Assistant'), E.mqtt.address, tr('IP address, without http and without :8123'), 'placeholder="192.168.1.10" required')}${field('q-user', tr('Username'), E.mqtt.username, '', 'autocapitalize="none" spellcheck="false"')}<label>${tr('Password')}<input type="password" id="q-pw" autocomplete="off">${E.mqtt.password_set ? ('<small>' + tr('Saved. Only fill this in to change it.') + '</small>') : ''}</label></div><div class="buttons"><button id="q-on">${tr('Connect')}</button><button type="button" class="soft" id="q-off" ${E.mqtt.enabled ? '' : 'hidden'}>${tr('Disconnect')}</button></div></form>
      <p class="msg" id="mq-m" hidden></p><p class="muted" id="mq-s"></p></div></details></div></section>
    <div class="two">${E.no_login ? '' : `<section class="card"><h2>${tr('Change password')}</h2><form id="pw"><label>${tr('Current password')}<input type="password" id="p-old" autocomplete="current-password" required></label><label>${tr('New password')}<input type="password" id="p-new" autocomplete="new-password" minlength="8" required></label><div class="buttons"><button>${tr('Change')}</button><button type="button" class="soft" id="b-off">${tr('Log out')}</button></div></form><p class="msg" id="pw-m" hidden style="margin-top:14px"></p></section>`}
    <section class="card"><h2>Demo</h2><p class="muted">${Z.mode === 'demo' ? tr('You are looking at made-up values.') : tr('Look around with made-up values without anything being connected. Your real data is kept.')}</p><div class="buttons" style="margin:14px 0 24px"><button class="soft" id="b-demo">${Z.mode === 'demo' ? (E.host ? tr('Back to the device') : tr('Leave demo')) : tr('View demo')}</button></div></section>${present ? `<section class="card" id="recording"><h2>${tr('Delete recording')}</h2><p class="muted">${tr('Removes history, oil consumption, events and tank entries, for example after a test with made-up values. Settings, firmware and passwords are kept. This cannot be undone.')}</p><div class="buttons" style="margin:14px 0 24px"><button class="soft" id="b-recording">${tr('Delete recording')}</button></div></section>` : ''}</div>`;

    const showIP = () => $$('.withIP').forEach(x => x.hidden = !$('#f-ip').value.trim()); showIP(); $('#f-ip').oninput = showIP;
    const formOptions = () => ({ name: $('#f-name').value.trim(), display_name: $('#f-display').value, static_ip: $('#f-ip').value.trim(), gateway: $('#f-gw').value.trim(), netmask: $('#f-netmask').value.trim(), simulation: $('#f-sim').checked, inverted: $('#f-inv').checked, log_telegrams: $('#f-tel').checked, api_key: $('#f-key').value.trim(), ota_password: $('#f-ota').value.trim() });
    const saveOptions = async () => { F = await api('firmware', formOptions()); };
    $('#fw').onsubmit = e => { e.preventDefault(); if (s.available) busy($('#b-build'), 'fw-m', async () => { await saveOptions(); await api('firmware/build', {}); follow(); }); };
    $('#b-yaml').onclick = e => busy(e.target, 'fw-m', async () => { await saveOptions(); location.href = 'api/firmware/yaml'; message('fw-m', tr('The file contains your API key and the update password, so do not share it.')); });
    $('#b-cancel').onclick = () => api('firmware/cancel', {}).catch(x => toast(x.message));
    $('#b-ota').onclick = e => busy(e.target, 'fw-m', async () => { const h = $('#g-host').value.trim(); if (!h) throw new Error(tr('Please enter the IP address in step 2')); await saveOptions(); await api('firmware/build', { host: h }); follow(); });
    // Web Serial only exists in Chrome and Edge, and only on localhost or over https
    const hasUSB = 'serial' in navigator;
    $('#b-usb').disabled = !hasUSB; $('#b-ip').hidden = !hasUSB;
    if (!hasUSB) {
      const n = $('#usb-no'); n.hidden = false;
      if (!isSecureContext && F.https_port) n.innerHTML = `${tr('USB only works over an encrypted address.')} <a href="https://${esc(location.hostname)}:${esc(F.https_port)}/#setup">${tr('Open the encrypted address</a> with Chrome or Edge on a computer. The browser will warn you once, because the certificate was issued by your own container. You need to log in there again.')}`;
      else n.textContent = isSecureContext ? tr('USB only works with Chrome or Edge on a computer. Open this page there.') : tr('USB only works over an encrypted address (https) and with Chrome or Edge on a computer.');
    }
    if (hasUSB && present) { $('#b-usb').className = 'soft'; $('#b-ota').className = ''; }
    $('#b-usb').onclick = () => {
      const a = formOptions(); if (Object.keys(a).some(k => a[k] !== F.options[k])) return message('fw-m', tr('You changed something above. Please rebuild the firmware first.'), false);
      perUSB(true);
    };
    $('#b-ip').onclick = () => perUSB(false);
    $('#b-dryRun').onclick = () => perUSB(true, true);
    const connInput = () => ({ host: $('#g-host').value.trim(), api_key: $('#g-key').value.trim() || (E.api_key_set ? '' : F.options.api_key) });
    $('#b-test').onclick = e => busy(e.target, 'ge-m', async () => { const r = await api('device/test', connInput()); message('ge-m', tr('{name} responds, ESPHome {version}, {n} values', { name: r.name, version: r.version, n: r.values }), true); });
    $('#ge').onsubmit = e => { e.preventDefault(); busy($('button', e.target), 'ge-m', async () => { const a = connInput(), r = await api('device/test', a); await api('device', a); E = { ...await api('settings'), showCopy: E.showCopy }; if ($('#ha-showCopy')) E.showCopy(); message('ge-m', tr('Connected to {x}', { x: r.name }), true); $('#g-key').value = ''; e.target.closest('.step').classList.add('done'); }); };
    $('#oil_form').onsubmit = e => { e.preventDefault(); busy($('button', e.target), 'oil_form-m', async () => { const z = { flow_rate: parseInput($('#o-ds').value, true), price: parseInput($('#o-pr').value, true), tank: parseInput($('#o-ta').value), low_oil_limit: parseInput($('#o-wa').value) }; if (Object.values(z).some(Number.isNaN)) throw new Error(tr('Please enter numbers only')); E = { ...await api('settings', z), showCopy: E.showCopy }; message('oil_form-m', tr('Settings saved'), true); }); };
    if ($('#pw')) { $('#pw').onsubmit = e => { e.preventDefault(); busy($('button', e.target), 'pw-m', async () => { await api('password', { old: $('#p-old').value, new: $('#p-new').value }); e.target.reset(); message('pw-m', tr('Changed. Other devices need to log in again.'), true); }); }; $('#b-off').onclick = async () => { await api('logout', {}); boot(); }; }
    $('#b-demo').onclick = async e => { e.target.disabled = true; try { await api('mode', { mode: Z.mode !== 'demo' ? 'demo' : E.host ? 'device' : '' }); location.hash = '#overview'; } catch (x) { toast(x.message); e.target.disabled = false; } };
    if ($('#b-recording')) $('#b-recording').onclick = async e => {
      const b = e.target; if (!b.dataset.confirm) { b.dataset.confirm = 1; b.textContent = tr('Really delete everything recorded?'); setTimeout(() => { delete b.dataset.confirm; b.textContent = tr('Delete recording'); }, 6000); return; }
      b.disabled = true; try { await api('recording', {}, 'DELETE'); toast(tr('Recording deleted')); } catch (x) { toast(x.message); } b.disabled = false; delete b.dataset.confirm; b.textContent = tr('Delete recording');
    };
    const copyRow = (n, value, other) => `<label>${n}<span class="copy"><input readonly class="mono" value="${esc(value)}" placeholder="${other}"><button type="button" class="soft" ${value ? '' : 'disabled'}>${tr('Copy')}</button></span></label>`;
    const showCopy = () => {
      $('#ha-showCopy').innerHTML = copyRow('Host', E.host, tr('connect in step 2 first')) + copyRow(tr('Encryption key'), !E.host ? '' : E.key_from_firmware ? F.options.api_key : '', E.host ? tr('see your secrets.yaml') : tr('connect in step 2 first'));
    };
    showCopy(); E.showCopy = showCopy;
    // Home Assistant does not trust the certificate the container issued itself, so it gets the http address
    const forHA = location.protocol === 'https:' && F.https_port && location.port === F.https_port ? `http://${location.hostname}:${F.http_port}` : location.origin;
    const showToken = () => { $('#int-showCopy').innerHTML = copyRow(tr('Address of Brenner:IO'), local ? '' : forHA, tr('http://<server address>:8080')) + copyRow(tr('Access key, read-only'), E.ha_token, ''); $('#int-repo').innerHTML = copyRow(tr('Address of the repository'), 'https://github.com/MarcelSchindel/brenner-io', ''); };
    const local = /^(localhost|127\.|\[::1\])/.test(location.hostname); $('#int-orts').hidden = !local; showToken();
    $('#int-update').onclick = async e => { const b = e.target; if (!b.dataset.confirm) { b.dataset.confirm = 1; b.textContent = tr('Really? Home Assistant will ask for it again'); return; } try { E = { ...await api('ha/token', {}), showCopy: E.showCopy }; showToken(); toast(tr('Key renewed')); } catch (x) { toast(x.message); } delete b.dataset.confirm; b.textContent = tr('Renew key'); };
    for (const x of $$('.copyfields')) x.onclick = async e => {
      if (e.target.tagName !== 'BUTTON') return; const i = $('input', e.target.parentNode);
      // The clipboard API only exists on localhost and over https, otherwise use the old way
      let ok = true; try { await navigator.clipboard.writeText(i.value); } catch { i.select(); ok = document.execCommand('copy'); }
      toast(ok ? tr('Copied') : tr('Please select and copy it yourself'));
    };
    const mqtt = (button, z, text) => busy(button, 'mq-m', async () => { const x = await api('mqtt', z); E.mqtt = x.mqtt; message('mq-m', text, true); $('#q-pw').value = ''; $('#q-off').hidden = !E.mqtt.enabled; update(); });
    $('#mq').onsubmit = e => { e.preventDefault(); mqtt($('#q-on'), { enabled: true, address: $('#q-addr').value, username: $('#q-user').value, password: $('#q-pw').value }, tr('Connected. You find the device “Brenner:IO” in Home Assistant under Settings, Devices & services, MQTT.')); };
    $('#q-off').onclick = e => mqtt(e.target, { enabled: false }, Z.ha.state === 'disconnected' ? tr('Turned off. The broker was not reachable, so delete the device “Brenner:IO” in Home Assistant yourself if needed.') : tr('Disconnected. Brenner:IO has been removed from Home Assistant.'));
    fwStatus(); if (s.running) follow(); update();
  }
  function fwStatus() {
    if (!$('#fw-done')) return; const s = F.status; $('#fw-done').hidden = !s.built_at || s.running || (s.success === false && s.job === 'build'); $('#b-cancel').hidden = !s.running; if ($('#b-build')) $('#b-build').disabled = s.running;
  }
  function follow() {
    log?.close(); const l = $('#fw-log'); l.hidden = false; l.textContent = ''; F.status.running = true; fwStatus();
    message('fw-m', tr('Running. The first time, ESPHome downloads its tools, which can take a while. You can leave this page.'));
    log = new EventSource('api/firmware/log');
    log.onmessage = e => { const atBottom = l.scrollTop + l.clientHeight > l.scrollHeight - 40; l.append(JSON.parse(e.data).join('\n') + '\n'); if (atBottom) l.scrollTop = l.scrollHeight; };
    log.addEventListener('end', e => { log.close(); F.status = JSON.parse(e.data); fwStatus(); if (F.status.success) l.hidden = true; message('fw-m', F.status.success ? (F.status.job === 'flash' ? tr('Flashed. The device is restarting.') : tr('The firmware is ready. Now it only needs to get onto the device.')) : tr('That did not work. The output below tells you why.'), !!F.status.success); });
    log.onerror = () => { log.close(); if (!gone) setTimeout(() => api('firmware').then(x => { F = x; if (F.status.running) follow(); else fwStatus(); }).catch(() => { }), 2000); };
  }
  // One run from firmware to connection; with flash = false only get the address and connect
  async function perUSB(withFlash, dryRun) {
    if (usbRunning) return; usbRunning = true;
    const demo = $('#b-demo'), button = $('#b-dryRun'); if (button) button.disabled = true;
    const parts = [['device', tr('Device found')], ...(withFlash ? [['flashing', tr('Flash firmware')]] : []), ['netz', tr('Restart and get address')], ['verb', tr('Connect')]];
    $('#usb').hidden = false; $('#usb-log').textContent = ''; $('#usb-k').innerHTML = ''; message('usb-m', '');
    $('#usb-a').innerHTML = parts.map(([k, t]) => `<li data-s="${k}"><span>${t}</span><small></small></li>`).join('');
    let current;
    const li = k => $(`#usb-a [data-s=${k}]`), active = k => { if (current) { li(current)?.classList.replace('active', 'good'); } current = k; li(k)?.classList.add('active'); };
    const small = t => { const e = li(current); if (e) $('small', e).textContent = t; };
    const log = t => { const l = $('#usb-log'); if (l) { l.append(t + '\n'); l.scrollTop = l.scrollHeight; } };
    const hold = e => e.preventDefault(), aborter = new AbortController(); stopUSB = aborter; $('#b-usb').disabled = $('#b-ip').disabled = true;
    try {
      active('device'); small(dryRun ? tr('With a real device, you select it here in the browser dialog.') : tr('Select it in the browser dialog, usually “USB JTAG/serial debug unit”.'));
      if (dryRun) message('usb-m', tr('Dry run: nothing is flashed and nothing is saved.'));
      const module = await import('./usb.js'), usb = dryRun ? module.dryRun : module, port = await usb.choose(); small('');
      $('#usb').scrollIntoView({ block: 'nearest', behavior: 'smooth' });
      if (withFlash) {
        const a = dryRun ? new Response() : await fetch('api/firmware/file'); if (!a.ok) throw new Error(tr('The firmware could not be loaded. Please rebuild it.'));
        const data = new Uint8Array(await a.arrayBuffer());
        active('flashing'); small(tr('Connecting to the chip. Keep the cable plugged in and this page open.')); if (!dryRun) addEventListener('beforeunload', hold);
        await usb.write(port, data, a.headers.get('X-MD5'), { log, progress: x => { small(tr('{x} %, keep the cable plugged in', { x: Math.round(x * 100) })); li('flashing')?.style.setProperty('--p', x); } });
        removeEventListener('beforeunload', hold); small('');
      }
      active('netz'); small(tr('Usually takes a few seconds.'));
      const ip = await usb.address(port, { log, headline: small, signal: aborter.signal }); small(ip);
      active('verb');
      if (dryRun) {
        await new Promise(q => setTimeout(q, 1200)); if (gone) return; li('verb')?.classList.replace('active', 'good');
        message('usb-m', tr('Dry run finished. Nothing was flashed. You need step 2 only with a real device, and even then it fills itself in.'), true);
        $('#usb-k').innerHTML = ('<button type="button">' + tr('View demo values') + '</button>'); $('#usb-k button').onclick = () => Z.mode === 'demo' ? location.hash = '#overview' : demo.click(); return;
      }
      if ($('#g-host')) $('#g-host').value = ip;
      const z = { host: ip, api_key: withFlash ? F.options.api_key : $('#g-key')?.value.trim() || (E.api_key_set ? '' : F.options.api_key) }; let r, f;
      for (let i = 0; i < 4 && !r && !aborter.signal.aborted; i++) { try { r = await api('device/test', z); } catch (x) { f = x; await new Promise(q => setTimeout(q, 2500)); } }
      if (!r) throw new Error(aborter.signal.aborted ? tr('Cancelled') : tr('The device has the address {ip}, but the server cannot reach it: {why} Is it on the same network? A VPN or separate networks (VLAN) can prevent this.', { ip, why: sentence(f.message) }));
      await api('device', z); E = { ...await api('settings'), showCopy: E.showCopy }; if ($('#ha-showCopy')) E.showCopy(); small(tr('{n} values', { n: r.values })); li('verb')?.classList.replace('active', 'good');
      message('usb-m', tr('Done, {x} is connected.', { x: r.name }) + ' ' + tr(F.options.simulation && withFlash ? 'You now see the made-up values from the device.' : 'You only still need the USB cable if it powers the device.'), true);
      if ($('#usb-k')) $('#usb-k').innerHTML = ('<a class="button" href="#overview">' + tr('Go to overview') + '</a><button type="button" class="soft" id="to-ha">' + tr('Connect to Home Assistant') + '</button>'); if ($('#to-ha')) $('#to-ha').onclick = () => $('#ha').scrollIntoView({ behavior: 'smooth' }); $('#ge')?.closest('.step').classList.add('done');
    } catch (x) { li(current)?.classList.replace('active', 'bad'); message('usb-m', x.message, false); } finally {
      removeEventListener('beforeunload', hold); usbRunning = false; if ($('#b-usb')) { $('#b-usb').disabled = $('#b-ip').disabled = !('serial' in navigator); $('#b-dryRun').disabled = false; }
    }
  }
  const update = () => {
    const q = $('#mq-s'); if (q) { const h = Z.ha; q.textContent = h.state === 'connected' ? tr('Status: connected, Home Assistant is receiving values') : h.text ? tr('Status: {x}', { x: trServer(h.text) }) : ''; q.closest('.step').classList.toggle('done', h.state === 'connected'); }
    const i = $('#int-connected'); if (i) {
      const c = !!Z.integration; i.hidden = !c; $('#int-todo').hidden = c; $('#int-access').hidden = !c; if (c) $('#ha').classList.add('done');
      // Once connected, the details are only needed for another Home Assistant
      const place = $(c ? '#int-access' : '#int-here'), x = $('#int-details'); if (x.parentNode !== place) place.append(x);
    }
    const s = $('#ge-s'); if (s) s.textContent = Z.mode === 'device' ? tr('Status: {x}', { x: trServer(Z.connection.text) }) + (Z.connection.state === 'connected' ? tr(' since {x}', { x: dayTime(Z.connection.since) }) : '') : ''; };
  Promise.all([api('settings'), api('firmware')]).then(([e, f]) => { E = e; F = f; if (!gone) render(); }).catch(e => toast(e.message));
  return { update, end: () => { gone = true; log?.close(); stopUSB?.abort(); } };
};

// --- Frame
function route() {
  if (!Z) return;
  const n = location.hash.slice(1), name = ['overview', 'history', 'oil', 'values', 'setup'].includes(n) ? n : 'overview';
  page?.end?.();
  $$('#nav a').forEach(a => a.hash === '#' + name ? a.setAttribute('aria-current', 'page') : a.removeAttribute('aria-current'));
  if (Z.mode === 'starting' && name !== 'setup') { $('#content').innerHTML = ('<p class="load">' + tr('Getting ready …') + '</p>'); page = {}; } else page = S[name]($('#content'));
  scrollTo(0, 0);
}
function gate(update) {
  source?.close(); page?.end?.(); page = null; Z = null; $('#nav').hidden = true; $('#notice').hidden = true;
  $('#content').innerHTML = `<section class="card gate"><h1 style="font-size:32px">${update ? tr('Welcome') : tr('Log in')}</h1>${update ? ('<p class="muted" style="margin-top:10px">' + tr('Set a password first. It protects this web interface and the keys of your device.') + '</p>') : ''}<form><input type="text" name="username" autocomplete="username" value="brennerio" hidden><label>${tr('Password')}<input type="password" id="p" required minlength="${update ? 8 : 1}" autocomplete="${update ? 'new-password' : 'current-password'}">${update ? ('<small>' + tr('At least 8 characters') + '</small>') : ''}</label><button>${update ? tr('Set password') : tr('Log in')}</button><p class="msg bad" role="alert" hidden></p></form></section>`;
  $('#p').focus();
  $('.gate form').onsubmit = async e => {
    e.preventDefault(); const b = $('button', e.target), f = $('.msg', e.target); b.disabled = true; f.hidden = true;
    try { await api(update ? 'password' : 'login', update ? { new: $('#p').value } : { password: $('#p').value }); boot(); } catch (x) { f.textContent = x.message; f.hidden = false; b.disabled = false; }
  };
}
let running = false;
async function boot() {
  if (running) return; running = true;
  try {
    const r = await fetch('api/session'), s = await r.json();
    if (!s.logged_in) return gate(s.password_missing);
    $('#nav').hidden = false; connecting();
    const sleep = setInterval(() => { if (Z) { clearInterval(sleep); if (!page) route(); } }, 50);
  } catch { showNotice(tr('The server does not respond. Trying again.'), 'bad'); setTimeout(boot, 4000); } finally { running = false; }
}
for (const e of $$('[data-tr]')) e.textContent = tr(e.textContent);
for (const e of $$('[data-label]')) { e.setAttribute('aria-label', tr(e.dataset.label)); if (e.id === 'theme') e.title = tr(e.dataset.label); }
$('#lang').textContent = LANG === 'de' ? 'EN' : 'DE'; $('#lang').title = LANG === 'de' ? 'Switch to English' : 'Auf Deutsch umschalten'; $('#lang').setAttribute('aria-label', $('#lang').title);
$('#lang').onclick = () => setLang(LANG === 'de' ? 'en' : 'de');
addEventListener('hashchange', route);
// The link in the notice leads to the end of the long setup page
$('#notice').addEventListener('click', e => { if (e.target.dataset.to) { let n = 0; const t = setInterval(() => { const x = $('#' + e.target.dataset.to); if (x || ++n > 40) clearInterval(t); x?.scrollIntoView({ block: 'center' }); }, 100); } });
boot();
