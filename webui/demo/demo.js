// Online demo for GitHub Pages: the real web interface with a made-up boiler that runs in the browser.
// Replaces fetch and EventSource for everything below api/. The boiler model is the one from ../demo.go.
import { LANG } from './i18n.js';

const REPO = 'https://github.com/MarcelSchindel/brenner-io' + (LANG === 'de' ? '/blob/main/README.de.md' : '');
const t = (en, de) => LANG === 'de' ? de : en;
const now = () => Date.now() / 1000, round = (x, n) => Math.round(x * 10 ** n) / 10 ** n;

const READINGS = `ems_bus|EMS bus|b;burner|Burner|b;fan|Fan|b;ignition|Ignition|b;oil_preheater|Oil preheater|b;boiler_pump|Boiler pump|b;circulation_pump|Circulation pump|b;hot_water_heating|Hot water heating|b;status_code|Status code|t;fault|Fault|t;boiler_temperature|Boiler temperature|n|°C|1;boiler_target_temperature|Boiler target temperature|n|°C;exhaust_temperature|Exhaust temperature|n|°C|1;flame_current|Flame current|n|µA|1;burner_starts|Burner starts|n;burner_runtime|Burner runtime|n|min;outdoor_temperature|Outdoor temperature|n|°C|1;hot_water_temperature|Hot water temperature|n|°C|1;hot_water_target_temperature|Hot water target temperature|n|°C;flow_target_circuit_1|Flow target circuit 1|n|°C;room_target_circuit_1|Room target circuit 1|n|°C|1;receive_errors|Receive errors|n`
  .split(';').map(x => x.split('|')).map(([key, name, kind, unit, decimals]) => ({ key, name, kind: { b: 'binary', t: 'text', n: 'number' }[kind], unit, decimals: +(decimals || 0) }));

// --- Boiler
const d = { boiler: 52, exhaust: 60, hotWater: 50, minutes: 148210, starts: 18090, on: false, dhw: false, since: 0 };
function outdoor(date) {
  const day = date / 864e5, hours = date.getHours() + date.getMinutes() / 60;
  return round(4 + 4.5 * Math.sin(day / 5.3) + 2 * Math.sin(day / 1.9) + 3 * Math.sin((hours - 9) / 24 * 2 * Math.PI), 1);
}
function step(ts, seconds) {
  const date = new Date(ts * 1000), h = date.getHours(), a = outdoor(date), night = h < 6 || h >= 22, room = night ? 17 : 21, m = seconds / 60;
  const flow = Math.round(room + (room - a) * 1.35 + 4);
  if (d.hotWater < 46 && !night) d.dhw = true; else if (d.hotWater > 55) d.dhw = false;
  const target = d.dhw ? 68 : flow + 8;
  d.hotWater -= (h === 6 || h === 7 || h === 19 ? .11 : .02) * m;
  let loss = .012 * (d.boiler - a) * (room - a) / 18, exhaustTarget = Math.max(a, 45);
  if (d.dhw) { loss += .5; d.hotWater += .55 * m; }
  d.boiler -= loss * m;
  if (d.on) { d.boiler += 1.75 * m; exhaustTarget = 150 + d.boiler * .15; d.minutes += m; }
  d.exhaust += (exhaustTarget - d.exhaust) * (1 - Math.exp(-m / 2.2));
  if (!d.on && d.boiler < target - 5) { d.on = true; d.since = ts; d.starts++; } else if (d.on && d.boiler > target + 5) { d.on = false; d.since = ts; }
  return {
    ems_bus: true, burner: d.on, fan: d.on, ignition: d.on && ts - d.since < 15, oil_preheater: d.on, boiler_pump: !night || a < 3, circulation_pump: h === 6 || h === 18,
    hot_water_heating: d.dhw, status_code: d.on ? '-H' : '0Y', fault: 'none', boiler_temperature: round(d.boiler, 1), boiler_target_temperature: target, exhaust_temperature: round(d.exhaust, 1),
    flame_current: d.on ? round(42 + Math.random() * 3, 1) : 0, burner_starts: d.starts, burner_runtime: Math.floor(d.minutes), outdoor_temperature: a, hot_water_temperature: round(d.hotWater, 1),
    hot_water_target_temperature: 55, flow_target_circuit_1: flow, room_target_circuit_1: room, receive_errors: 0,
  };
}

// --- 60 days of history, one entry per minute
const dayOf = ts => { const x = new Date(ts * 1000); return `${x.getFullYear()}-${String(x.getMonth() + 1).padStart(2, '0')}-${String(x.getDate()).padStart(2, '0')}`; };
const START = (() => { const x = new Date(); x.setHours(0, 0, 0, 0); x.setDate(x.getDate() - 60); return x / 1000; })();
const times = [], series = {}, runs = [], days = new Map();
let last;
function record(ts, seconds) {
  const m0 = d.minutes, s0 = d.starts, was = d.on;
  last = step(ts, seconds);
  if (d.on && !was) runs.push({ start: ts, end: 0 }); else if (!d.on && was) runs.at(-1).end = ts;
  const k = dayOf(ts); let x = days.get(k); if (!x) days.set(k, x = { minutes: 0, starts: 0 });
  x.minutes += d.minutes - m0; x.starts += d.starts - s0;
}
function keep(ts) { times.push(ts); for (const r of READINGS) if (r.kind !== 'text') (series[r.key] ||= []).push(+last[r.key]); }
for (let ts = START, end = now(); ts < end; ts += 60) { record(ts, 60); keep(ts); }

function history(key, hours, n) {
  const to = Math.floor(now()), from = to - hours * 3600, s = series[key];
  if (!s) throw 'Unknown value';
  const b = Array.from({ length: n }, () => [0, 0, Infinity, -Infinity]);
  for (let i = times.length - 1; i >= 0 && times[i] >= from; i--) { const x = b[Math.min(n - 1, Math.floor((times[i] - from) * n / (to - from)))], v = s[i]; x[0] += v; x[1]++; x[2] = Math.min(x[2], v); x[3] = Math.max(x[3], v); }
  let previous = null;
  return { from, to, points: b.map((x, i) => previous = [Math.floor(from + (to - from) * i / n), ...(x[1] ? [round(x[0] / x[1], 3), x[2], x[3]] : previous ? previous.slice(1) : [null, null, null])]) };
}

// --- Settings and tank, gone after a reload
const settings = { api_key_set: false, flow_rate: 2, ha_token: '', host: '', key_from_firmware: false, low_oil_limit: 0, market_price_enabled: false, mode: 'demo', mqtt: { address: '', enabled: false, password_set: false, username: '' }, no_login: true, price: 1, tank: 0 };
let tank = [{ id: 1, time: START, kind: 'refuel', amount: 1500, price: 1.02, level: 2650, meter: 148210 }];
const tankLiters = () => { const x = tank.at(-1); return x ? round(Math.max(0, x.level - (d.minutes - x.meter) / 60 * settings.flow_rate), 1) : null; };
function dayValues(n) {
  const out = [], rate = settings.flow_rate / 60, x = new Date(); x.setHours(12, 0, 0, 0); x.setDate(x.getDate() - n + 1);
  for (let i = 0; i < n; i++, x.setDate(x.getDate() + 1)) { const day = dayOf(x / 1000), v = days.get(day); out.push({ day, liters: round((v?.minutes || 0) * rate, 2), minutes: Math.round(v?.minutes || 0), starts: v?.starts || 0, outdoor: n > 8 && v ? outdoor(x) : null, has_data: !!v }); }
  return out;
}
function oil() {
  const v = dayValues(31), today = v.at(-1), month = v.filter(x => x.day.slice(0, 7) === today.day.slice(0, 7)).reduce((a, x) => a + x.liters, 0), average = round(v.slice(-15, -1).reduce((a, x) => a + x.liters, 0) / 14, 2), l = tankLiters();
  return { today: today.liters, today_minutes: today.minutes, today_starts: today.starts, yesterday: v.at(-2).liters, month: round(month, 1), month_cost: round(month * settings.price, 2), average, average_days: 14, tank_liters: l, tank_size: settings.tank || 3000, days_left: l == null ? null : Math.floor(l / average), low: settings.low_oil_limit > 0 && l != null && l <= settings.low_oil_limit, flow_rate: settings.flow_rate, price: settings.price };
}
const live = () => ({ mode: 'demo', connection: { state: 'demo', text: 'Made-up values', since: 0, name: 'Demo boiler' }, values: Object.fromEntries(READINGS.map(({ key, ...r }) => [key, { ...r, value: last[key], time: now() }])), oil: oil(), time: Math.floor(now()), burner_since: Math.floor(d.since), ha: { state: 'off', text: '' } });

// --- Answers
const ONLY_REAL = t('This only works in your own Brenner:IO. This page is a demo in the browser', 'Das geht nur im eigenen Brenner:IO. Diese Seite ist eine Demo im Browser');
const DAY = 86400;
const events = [{ time: START + 48 * DAY + 41100, kind: 'resolved', text: 'Fault 6A 577 (class 10) cleared' }, { time: START + 48 * DAY + 39600, kind: 'fault', text: 'Fault 6A 577 (class 10)' }];
const firmware = { host: '', https_port: '', options: { name: 'brennerio', display_name: 'Brenner:IO', static_ip: '', gateway: '', netmask: '255.255.255.0', inverted: false, log_telegrams: false, simulation: false, api_key: '', ota_password: '' }, status: { available: true, running: false, job: '', success: null, built_at: 0 } };
function answer(method, path, q, body) {
  if (method === 'GET') switch (path) {
    case 'session': return { logged_in: true, no_login: true, password_missing: false, version: 'demo' };
    case 'settings': return settings;
    case 'history': return history(q.get('key'), +q.get('hours') || 24, +q.get('n') || 288);
    case 'burner-runs': { const from = now() - Math.min(192, +q.get('hours') || 24) * 3600; return runs.filter(r => !r.end || r.end > from).map(r => ({ start: Math.floor(Math.max(from, r.start)), end: r.end && Math.floor(r.end) })); }
    case 'days': return dayValues(+q.get('n') || 30);
    case 'events': return events;
    case 'tank': return tank;
    case 'market-price': return { enabled: false, market: null };
    case 'firmware': return firmware;
  }
  if (method === 'POST' && path === 'settings' && !body.market_price_enabled) {
    if ('flow_rate' in body && !(body.flow_rate >= .5 && body.flow_rate <= 20)) throw 'The flow rate must be between 0.5 and 20 liters per hour';
    for (const k of ['flow_rate', 'price', 'tank', 'low_oil_limit']) if (typeof body[k] === 'number') settings[k] = body[k];
    push(); return settings;
  }
  if (method === 'POST' && path === 'tank') {
    const x = { price: 0, ...body, id: Date.now(), time: Math.floor(now()), meter: d.minutes };
    if (x.kind === 'refuel' && !x.amount) throw 'Please enter the amount delivered';
    if (x.kind === 'refuel' && !x.level) x.level = round((tankLiters() || 0) + x.amount, 1);
    if (x.kind === 'reading') x.amount = x.price = 0;
    if (settings.tank && x.level > settings.tank) throw 'According to the settings, that does not fit into the tank';
    tank = [...tank, x]; push(); return x;
  }
  if (method === 'DELETE' && path.startsWith('tank/')) { tank = tank.filter(x => x.id !== +path.slice(5)); push(); return true; }
  throw ONLY_REAL;
}

const listeners = new Set(), realFetch = window.fetch.bind(window);
const push = () => setTimeout(() => { const data = JSON.stringify(live()); for (const l of listeners) l.onmessage?.({ data }); });
let recorded = times.at(-1), before = now();
setInterval(() => { // after a pause in the background, catch up in steps of at most a minute
  const to = now(); let ts = before;
  while (ts < to) { const s = Math.min(60, to - ts); ts += s; record(ts, s); if (ts - recorded >= 60) { keep(ts); recorded = ts; } }
  before = to; push();
}, 2000);

window.fetch = async (url, o = {}) => {
  if (!String(url).startsWith('api/')) return realFetch(url, o);
  const u = new URL(url, 'http://demo/'); let status = 200, body;
  try { body = answer(o.method || 'GET', u.pathname.slice(5), u.searchParams, o.body ? JSON.parse(o.body) : {}); } catch (e) { status = 400; body = { error: String(e) }; }
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
};
window.EventSource = class { constructor() { this.readyState = 1; listeners.add(this); push(); } close() { this.readyState = 2; listeners.delete(this); } addEventListener() { } };

// --- What is different on this page
addEventListener('click', e => {
  const a = e.target.closest?.('a[href^="api/"]'); if (!a) return;
  e.preventDefault();
  const [sep, point] = LANG === 'de' ? [';', ','] : [',', '.'], f = x => x == null ? '' : String(x).replace('.', point);
  const rows = dayValues(61).filter(x => x.has_data).map(x => [x.day, f(x.liters), f(x.minutes), f(x.starts), f(x.outdoor)].join(sep));
  const link = Object.assign(document.createElement('a'), { download: 'brennerio-days.csv', href: URL.createObjectURL(new Blob(['\ufeff' + [t('Day,Liters,Burner minutes,Starts,Outdoor temperature', 'Tag;Liter;Brennerminuten;Starts;Außentemperatur'), ...rows].join('\r\n') + '\r\n'], { type: 'text/csv' })) });
  link.click(); URL.revokeObjectURL(link.href);
}, true);
const notice = document.getElementById('notice');
new MutationObserver(() => {
  const a = notice.querySelector('a[href="#setup"]');
  if (a) { a.href = REPO; a.target = '_blank'; a.rel = 'noopener'; a.textContent = t('Get Brenner:IO on GitHub', 'Brenner:IO auf GitHub'); }
}).observe(notice, { childList: true });
