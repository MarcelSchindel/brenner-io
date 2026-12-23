// Brenner:IO in Home Assistant: dashboard in the sidebar (brennerio-panel) and a card for other dashboards (brennerio-card)
const BASE = new URL('.', import.meta.url).href;
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
const DE = {
  "less than a minute": "weniger als einer Minute",
  "{n} days": "{n} Tagen",
  "one minute": "einer Minute",
  "{n} minutes": "{n} Minuten",
  "Burned today": "Heute verbrannt",
  "In the tank": "Im Tank",
  "Setup": "Einrichtung",
  "Boiler over the last 24 hours": "Kessel in den letzten 24 Stunden",
  "Boiler temperature": "Kesseltemperatur",
  "Burner on": "Brenner an",
  "Oil used in two weeks": "Ölverbrauch in zwei Wochen",
  "Running right now": "Gerade in Betrieb",
  "Sidebar": "Seitenleiste",
  "Hot water": "Warmwasser",
  "Outdoor": "Draußen",
  "Exhaust": "Abgas",
  "Flow target": "Vorlauf-Soll",
  "Oil lasts for": "Öl reicht noch",
  "This month": "Diesen Monat",
  "Per day": "Pro Tag",
  "Heating oil price today": "Heizölpreis heute",
  "The burner is running": "Der Brenner läuft",
  "The burner is taking a break": "Der Brenner macht Pause",
  "No values right now": "Gerade keine Werte",
  "Brenner:IO cannot be reached right now or is still being set up.": "Brenner:IO ist gerade nicht erreichbar oder wird noch eingerichtet.",
  "Test: the device makes these values up. They do not come from a boiler.": "Test: Diese Werte denkt sich das Gerät aus. Sie kommen nicht von einer Heizung.",
  "Demo: these values are made up.": "Demo: Diese Werte sind erfunden.",
  "Brenner:IO has no connection to the device at the boiler right now.": "Brenner:IO hat gerade keine Verbindung zum Gerät an der Heizung.",
  "The device is running but receives nothing from the boiler. Is the jack plugged in firmly?": "Das Gerät läuft, empfängt aber nichts von der Heizung. Sitzt der Klinkenstecker fest?",
  "Fan running": "Gebläse läuft",
  "Fan stopped": "Gebläse steht",
  "Tank level missing": "Tankstand fehlt noch",
  "Average of the last 14 days": "Schnitt der letzten 14 Tage",
  "per liter, German average": "pro Liter, Schnitt Deutschland",
  "today so far": "heute bis jetzt",
  "Brenner:IO does not respond: {e}": "Brenner:IO antwortet nicht: {e}",
  "for {d}": "seit {d}",
  "Boiler temperature, target {n} °C": "Kesseltemperatur, Ziel {n} °C",
  "Switch to “{name}”": "Zu „{name}“",
  "⚠ Boiler fault: {f}": "⚠ Störung an der Heizung: {f}",
  "Oil is running low: about {n} liters left.": "Das Öl wird knapp: noch etwa {n} Liter.",
  "Target {n} °C": "Ziel {n} °C",
  "Room target {n} °C": "Raum-Soll {n} °C",
  "days": "Tage",
  "Tank {n} % full": "Tank zu {n} % voll",
  "about {n}": "etwa {n}",
  "on": "an",
  "off": "aus",
  "No data": "Keine Angaben",
  "The history cannot be reached right now.": "Der Verlauf ist gerade nicht erreichbar.",
  "No values from the last 24 hours yet.": "Noch keine Werte aus den letzten 24 Stunden.",
  "No consumption recorded yet.": "Noch kein Verbrauch erfasst.",
  "Boiler temperature over the last 24 hours, between {a} and {b} degrees": "Kesseltemperatur der letzten 24 Stunden, zwischen {a} und {b} Grad",
  "{time}, burner on": "{time} Uhr, Brenner an",
  "{time}, burner off": "{time} Uhr, Brenner aus",
  "Oil used per day in liters": "Ölverbrauch pro Tag in Litern",
  "{h} h running, {n} starts": "{h} h Laufzeit, {n} Starts",
  "Boiler pump": "Kesselkreispumpe",
  "Circulation pump": "Zirkulationspumpe",
  "Hot water heating": "Warmwasserbereitung",
  "Fan": "Gebläse",
  "Ignition": "Zündung",
  "Oil preheater": "Ölvorwärmer",
};
let lang = 'en', locale = 'en-GB';
const t = (text, vars) => { const x = lang === 'de' ? DE[text] ?? text : text; return vars ? x.replace(/\{(\w+)\}/g, (m, k) => vars[k] ?? m) : x; };
// Messages from Brenner:IO arrive in English
const SERVER_DE = [
  [/^Lost connection to the device$/, 'Verbindung zum Gerät verloren'],
  [/^Connecting to (.+)$/, 'Verbinde mit $1'],
  [/^Connected to (.+)$/, 'Verbunden mit $1'],
  [/^(.+) is reachable, but there is no ESPHome device$/, '$1 ist erreichbar, aber dort läuft kein ESPHome-Gerät'],
  [/^(.+) does not respond, is the device on and the address correct\?$/, '$1 antwortet nicht, ist das Gerät an und stimmt die Adresse?'],
  [/^the API key does not match the device$/i, 'Der API-Schlüssel passt nicht zum Gerät'],
  [/^Brenner:IO cannot be reached at (.+)$/, 'Brenner:IO ist unter $1 nicht erreichbar'],
  [/^Brenner:IO answered with error (.+)$/, 'Brenner:IO antwortet mit Fehler $1'],
  [/^The access key is wrong$/, 'Der Zugangsschlüssel stimmt nicht'],
  [/^The web interface now shows the real boiler\. Add Brenner:IO again and delete the demo$/, 'Die Oberfläche zeigt jetzt die echte Heizung. Füg Brenner:IO neu hinzu und lösch die Demo'],
  [/^The web interface is in demo mode or not set up$/, 'Die Oberfläche ist gerade im Demo-Modus oder nicht eingerichtet'],
  [/^(.+) \(class (.+)\)$/, '$1 (Klasse $2)'],
];
const tServer = s => { if (lang === 'de' && s) for (const [re, de] of SERVER_DE) if (re.test(s)) return s.replace(re, de); return s; };
const num = (x, n = 1, min = n) => x == null || Number.isNaN(x) ? '–' : new Intl.NumberFormat(locale, { minimumFractionDigits: min, maximumFractionDigits: n }).format(x);
const euro = x => x == null ? '–' : new Intl.NumberFormat(locale, { style: 'currency', currency: 'EUR' }).format(x);
const clock = ts => new Date(ts * 1000).toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit' });
const dayDate = s => new Date(s + 'T12:00:00');
const duration = s => { const m = Math.floor(Math.max(0, s) / 60), h = Math.floor(m / 60), d = Math.floor(h / 24); return m < 1 ? t('less than a minute') : d > 1 ? t('{n} days', { n: d }) : h ? `${h} h ${m % 60} min` : m === 1 ? t('one minute') : t('{n} minutes', { n: m }); };
const isFault = s => typeof s === 'string' && s !== '' && s.toLowerCase() !== 'none';

let fontsLoaded = false;
function fonts() {
  if (fontsLoaded) return; fontsLoaded = true;
  for (const [n, g] of [['Regular', '400'], ['SemiBold', '600'], ['Bold', '700']]) {
    const f = new FontFace('BrennerPoppins', `url(${BASE}fonts/${n}.woff2)`, { weight: g });
    document.fonts.add(f); f.load().catch(() => { });
  }
}

const CSS = `
:host{display:block;--ground:#f6ead6;--card:#fffaf0;--hollow:#f3e6cf;--text:#22303a;--muted:#53616b;--rule:#e6d8bd;--field:#2c4753;--button:#b4540f;--accent:#b4540f;--orange:#c9651b;--line:#15799f;--bar:#c9651b;--light:#e59a52;--petrol:#2f6f86;--bad:#a3261f;--good:#2f6b57;font:400 16px/1.5 BrennerPoppins,Poppins,sans-serif;color:var(--text);-webkit-font-smoothing:antialiased}
:host([dark]){--ground:#141d22;--card:#1c2a32;--hollow:#24353e;--text:#f2ebdd;--muted:#a9b7bd;--rule:#30434d;--field:#22394a;--accent:#f0a46a;--line:#3a9cc4;--bar:#cf712a;--petrol:#6fb1c6;--good:#7cc4a4}
*{box-sizing:border-box;min-width:0}h2,p,ul,dl,dd{margin:0}[hidden]{display:none!important}
.page{min-height:100vh;background:var(--ground);padding-bottom:max(32px,env(safe-area-inset-bottom))}
.top{max-width:1320px;margin:0 auto;padding:max(14px,env(safe-area-inset-top)) 20px 12px;display:flex;align-items:center;gap:12px}
.logo{font-weight:700;font-size:26px;letter-spacing:-.025em;display:flex;align-items:center;gap:10px;margin-right:auto;white-space:nowrap}.logo .v{width:28px;height:36px;fill:none;stroke:var(--orange)}.logo .p{height:.76em;width:.304em;margin:0 .05em 0 .07em;vertical-align:-.03em}
.top a,.top button{min-height:44px;display:inline-flex;align-items:center;padding:0 14px;border:0;border-radius:12px;background:none;color:var(--text);font:600 15px BrennerPoppins,Poppins,sans-serif;text-decoration:none;cursor:pointer}.top a:hover,.top button:hover{background:var(--hollow)}.top button svg{width:24px;height:24px;fill:none;stroke:currentColor;stroke-width:2;stroke-linecap:round}
:focus-visible{outline:3px solid var(--orange);outline-offset:2px}
main{max-width:1320px;margin:0 auto;padding:0 20px;display:grid;gap:20px}
.notice{padding:12px 18px;border-radius:14px;background:#ffd84a;color:#22303a;font-weight:600}.notice.red{background:var(--bad);color:#fff}
.hero{background:var(--field);color:#fffaf0;border-radius:32px;padding:clamp(22px,4cqw,52px);display:grid;grid-template-columns:minmax(0,1fr) auto;gap:24px;align-items:center}
.shell{container-type:inline-size}
.hero .headline{font-size:clamp(25px,4.6cqw,54px);line-height:1.1;font-weight:700;letter-spacing:-.02em;text-wrap:balance}.hero .sub{color:#cfdcdf;margin-top:8px}
.big{font-size:clamp(66px,13.5cqw,164px);line-height:1;font-weight:700;letter-spacing:-.05em;margin-top:clamp(14px,3cqw,40px);cursor:pointer}.big small{font-size:.36em;font-weight:600;vertical-align:.9em;letter-spacing:0;margin-left:.1em}
.picture{display:flex;gap:26px;align-items:stretch}.picture svg{height:clamp(190px,34cqw,390px);width:auto}.picture dl{display:flex;flex-direction:column;justify-content:space-between;padding:7% 0 6%}.picture dt{color:#cfdcdf;font-size:15px}.picture dd{font-size:22px;font-weight:700;line-height:1.3;cursor:pointer}
.glow,.core{transition:fill .6s}.glow{fill:#4a606b}.core{fill:transparent}.on .glow{fill:#f28a35}.on .core{fill:#ffd84a}.on .flicker{animation:l 1.6s ease-in-out infinite alternate;transform-origin:20px 48px}
@keyframes l{0%{transform:scale(1,1)}40%{transform:scale(.97,1.035) skewX(1deg)}100%{transform:scale(1.02,.98) skewX(-1.2deg)}}
.tank{fill:#1d3039}.level{fill:#6fb1c6;transition:y 1s}
.row{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:20px}
.row:has(>[hidden]){grid-template-columns:repeat(3,minmax(0,1fr))}
.tile{background:var(--card);border:0;border-radius:20px;padding:20px 24px;text-align:left;font:inherit;color:inherit;cursor:pointer}.tile:hover{background:var(--hollow)}.tile span,.tile small{display:block;color:var(--muted);font-size:15px}.tile b{display:block;font-size:clamp(24px,2.6cqw,36px);line-height:1.3;font-weight:700;letter-spacing:-.02em}.tile small{font-size:14px;min-height:21px}
.card{background:var(--card);border-radius:28px;padding:clamp(18px,2.6cqw,32px)}.card h2{font-size:clamp(20px,2.2cqw,27px);line-height:1.2;font-weight:700;letter-spacing:-.015em;margin-bottom:14px}
.two{display:grid;grid-template-columns:3fr 2fr;gap:20px}
.list{list-style:none;padding:0}.list li{display:flex;justify-content:space-between;gap:14px;padding:11px 0;border-top:1px solid var(--rule);color:var(--muted);cursor:pointer}.list li:first-child{border:0}.list .on{color:var(--text);font-weight:600}.list li::before{content:"";width:10px;height:10px;border-radius:50%;background:var(--rule);align-self:center}.list li.on::before{background:var(--orange)}.list li span:first-of-type{flex:1}
.chart{position:relative;min-height:240px}.chart svg{display:block;width:100%;touch-action:pan-y}.chart text{fill:var(--muted);font-size:13px}.grid{stroke:var(--rule)}.curve{fill:none;stroke:var(--line);stroke-width:2;stroke-linejoin:round}.run,.column{fill:var(--bar)}.column.light{opacity:.55}.thread{stroke:var(--muted);stroke-dasharray:3 3}.knot{fill:var(--line);stroke:var(--card);stroke-width:2}
.tip{position:absolute;top:0;transform:translateX(-50%);background:#22303a;color:#fffaf0;border-radius:10px;padding:8px 12px;font-size:13px;line-height:1.4;white-space:nowrap;pointer-events:none}.tip b{display:block;font-size:15px}
.legend{display:flex;gap:20px;color:var(--muted);font-size:14px;margin-top:8px}.legend i{display:inline-block;width:18px;height:4px;border-radius:2px;background:var(--line);margin-right:8px;vertical-align:middle}.legend .o{height:10px;background:var(--bar)}
.empty{color:var(--muted);padding:40px 0;text-align:center}
@container(max-width:900px){.row:has(>[hidden])>:nth-child(3){grid-column:span 2}.row,.row:has(>[hidden]){grid-template-columns:repeat(2,minmax(0,1fr));gap:12px}.two{grid-template-columns:minmax(0,1fr)}.tile{padding:14px 16px}}
@container(max-width:600px){.top{padding-inline:12px;gap:6px}.top a,.top button{padding:0 10px}.logo{font-size:23px}.hero{grid-template-columns:minmax(0,1fr);border-radius:26px}.picture svg{height:190px}main{padding:0 12px;gap:14px}}
.cardonly .hero{border-radius:var(--ha-card-border-radius,28px);padding:clamp(20px,6cqw,44px)}
@media(prefers-reduced-motion:reduce){*{animation:none!important;transition:none!important}}`;

const hero = () => `<section class="hero"><div><div class="headline" id="headline"></div><p class="sub" id="subline"></p><p class="big" data-e="values_boiler_temperature"><span id="boiler">–</span><small>°C</small></p><p class="sub" id="target"></p></div>
<div class="picture" id="picture"><svg viewBox="0 0 40 100" aria-hidden="true"><g class="flicker"><path class="glow" d="M21 0C25 11 37 17 37 31A17 16.500 0 0 1 3 31C3 23 8 19 10.500 11C14 14 16 16 16.500 20C20 14 22 8 21 0Z"/><path class="core" d="M20.500 23C23 29 28.500 31 28.500 38A8.500 8.500 0 0 1 11.500 38C11.500 32 18 30 20.500 23Z"/></g><clipPath id="drop"><path d="M20 53C26 63 36 71 36 82A16 16 0 0 1 4 82C4 71 14 63 20 53Z"/></clipPath><g clip-path="url(#drop)"><rect class="tank" y="50" width="40" height="50"/><rect class="level" id="level" y="53" width="40" height="50"/></g></svg>
<dl><div><dt>${t('Burned today')}</dt><dd id="today" data-e="oil_today">–</dd></div><div><dt>${t('In the tank')}</dt><dd id="tank" data-e="oil_tank">–</dd></div></dl></div></section>`;
const tile = (e, n) => `<button class="tile" data-e="${e}"><span>${n}</span><b>–</b><small></small></button>`;
const page = () => `<div class="page"><header class="top"><button id="menu" aria-label="${t('Sidebar')}" hidden><svg viewBox="0 0 24 24"><path d="M4 7h16M4 12h16M4 17h16"/></svg></button>
<div class="logo" role="img" aria-label="Brenner:IO"><svg class="v" viewBox="0 0 34 42"><path d="M17 3C22 11 31 18 31 27A14 13 0 0 1 3 27C3 18 12 11 17 3Z" stroke-width="3.2" stroke-linejoin="round"/><path d="M11 21l5 4.500-5 4.500M18 31h6" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/></svg><span>Brenner<svg class="p" viewBox="0 0 40 100"><path fill="var(--orange)" d="M21 0C25 11 37 17 37 31A17 16.500 0 0 1 3 31C3 23 8 19 10.500 11C14 14 16 16 16.500 20C20 14 22 8 21 0Z"/><path fill="var(--petrol)" d="M20 53C26 63 36 71 36 82A16 16 0 0 1 4 82C4 71 14 63 20 53Z"/></svg>IO</span></div>
<button id="switch" hidden></button><a id="url" target="_blank" rel="noopener">${t('Setup')}</a></header>
<main><div class="notice" id="notice" role="status" hidden></div>${hero()}
<section class="row">${tile('values_hot_water_temperature', t('Hot water'))}${tile('values_outdoor_temperature', t('Outdoor'))}${tile('values_exhaust_temperature', t('Exhaust'))}${tile('values_flow_target_circuit_1', t('Flow target'))}</section>
<section class="card"><h2>${t('Boiler over the last 24 hours')}</h2><div class="chart" id="d-boiler"></div><p class="legend"><span><i></i>${t('Boiler temperature')}</span><span><i class="o"></i>${t('Burner on')}</span></p></section>
<section class="row">${tile('oil_days_left', t('Oil lasts for'))}${tile('oil_month', t('This month'))}${tile('oil_average', t('Per day'))}${tile('oil_market_price', t('Heating oil price today'))}</section>
<div class="two"><section class="card"><h2>${t('Oil used in two weeks')}</h2><div class="chart" id="d-oil"></div></section><section class="card"><h2>${t('Running right now')}</h2><ul class="list" id="running"></ul></section></div></main></div>`;
const RUNNING = ['boiler_pump', 'circulation_pump', 'hot_water_heating', 'fan', 'ignition', 'oil_preheater'];

function steps(min, max, n = 4) {
  const r = (max - min) / n, p = 10 ** Math.floor(Math.log10(r)), s = [1, 2, 2.5, 5, 10].find(f => f * p >= r) * p, out = [];
  for (let x = Math.floor(min / s) * s; x < max + s * .999; x += s) out.push(+x.toFixed(6));
  return out;
}

// 55.25, 55.50 and 55.75 instead of rounded and seemingly uneven labels
const axisDecimals = list => [0, 1].find(n => list.every(v => Math.abs(v * 10 ** n - Math.round(v * 10 ** n)) < 1e-6)) ?? 2;

class Base extends HTMLElement {
  constructor() { super(); this.attachShadow({ mode: 'open' }); this.shadowRoot.addEventListener('click', e => this._click(e)); this._charts = new Map(); this._ro = new ResizeObserver(es => es.forEach(e => this._charts.get(e.target)?.())); }
  set hass(h) { const old = this._hass; this._hass = h; this.toggleAttribute('dark', !!h.themes?.darkMode);
    const l = h.language?.startsWith('de') ? 'de' : 'en';
    if (l !== this._lang) { this._lang = lang = l; locale = l === 'de' ? 'de-DE' : 'en-GB'; if (old && this._sub) { this._view = null; this._charts.clear(); this._build(); this._update(); } }
    if (!old) this._start(); }
  get hass() { return this._hass; }
  connectedCallback() { fonts(); if (this._hass) this._start(); }
  disconnectedCallback() { this._sub?.then(f => f()).catch(() => { }); this._sub = null; clearInterval(this._timer); this._timer = null; }
  _start() {
    if (!this.isConnected || this._sub) return;
    this._build();
    this._sub = this._hass.connection.subscribeMessage(x => { this._all = x; this._update(); }, { type: 'brennerio/subscribe' });
    this._sub.catch(e => this._say(t('Brenner:IO does not respond: {e}', { e: e.message || e.code }), true));
    this._timer = setInterval(() => this._tick(), 60000);
  }
  $(s) { return this.shadowRoot.querySelector(s); }
  _tick() { this._update(); }
  _say() { }
  // A tap opens Home Assistant's usual detail view
  _click(e) {
    const k = e.composedPath().find(x => x.dataset?.e)?.dataset.e, id = this._view?.entities[k];
    if (id) this.dispatchEvent(new CustomEvent('hass-more-info', { bubbles: true, composed: true, detail: { entityId: id } }));
  }
  _hero() {
    const v = this._view, d = v?.data, known = v?.ok && ['connected', 'demo'].includes(d?.connection.state), w = k => known ? d.values[k]?.value ?? null : null, o = k => v?.ok ? d.oil[k]?.value ?? null : null;
    const on = w('burner');
    this.$('#picture').classList.toggle('on', on === true);
    this.$('#headline').textContent = on === true ? t('The burner is running') : on === false ? t('The burner is taking a break') : t('No values right now');
    this.$('#subline').textContent = on == null ? (tServer(v?.error || d?.connection.text) || '') : t('for {d}', { d: duration(Date.now() / 1000 - d.burner_since) });
    this.$('#boiler').textContent = num(w('boiler_temperature'), 1);
    this.$('#target').textContent = w('boiler_target_temperature') != null ? t('Boiler temperature, target {n} °C', { n: num(w('boiler_target_temperature'), 0) }) : t('Boiler temperature');
    this.$('#today').textContent = o('today') == null ? '–' : `${num(o('today'), 1)} L`; this.$('#tank').textContent = o('tank') == null ? '–' : `${num(o('tank'), 0)} L`;
    const full = o('tank') != null && d.tank_size ? Math.min(1, o('tank') / d.tank_size) : o('tank') != null ? 1 : 0;
    this.$('#level').setAttribute('y', 53 + 45 * (1 - full));
    return { w, o, d, known };
  }
  _chart(el, f) { const draw = () => el.clientWidth && f(el.clientWidth); this._charts.set(el, draw); this._ro.observe(el); draw(); }
}

class BrennerPanel extends Base {
  set narrow(x) { this._narrow = x; const m = this.$('#menu'); if (m) m.hidden = !x; }
  _build() {
    this.shadowRoot.innerHTML = `<style>${CSS}</style><div class="shell">${page()}</div>`;
    this.$('#menu').hidden = !this._narrow;
    this.$('#menu').onclick = () => this.dispatchEvent(new CustomEvent('hass-toggle-menu', { bubbles: true, composed: true }));
    this.$('#switch').onclick = () => { this._index = (this._index || 0) + 1; this._view = null; this._update(); };
  }
  _say(text, red) { const h = this.$('#notice'); h.textContent = text; h.hidden = !text; h.className = 'notice' + (red ? ' red' : ''); }
  _tick() { this._update(); this._load(); }
  _update() {
    const a = this._all || [];
    if (!a.length) return this._say(t('Brenner:IO cannot be reached right now or is still being set up.'), true);
    const before = this._view?.id; this._view = a[(this._index || 0) % a.length];
    const { w, o, d, known } = this._hero(), v = this._view;
    this.$('#switch').hidden = a.length < 2; this.$('#switch').textContent = a.length > 1 ? t('Switch to “{name}”', { name: a[((this._index || 0) + 1) % a.length].title }) : '';
    this.$('#url').href = v.url + '/#setup';
    const st = w('fault');
    if (!v.ok) this._say(tServer(v.error), true);
    else if (d.connection.simulated) this._say(t('Test: the device makes these values up. They do not come from a boiler.'));
    else if (isFault(st)) this._say(t('⚠ Boiler fault: {f}', { f: tServer(st) }), true);
    else if (v.demo) this._say(t('Demo: these values are made up.'));
    else if (!known) this._say(t('Brenner:IO has no connection to the device at the boiler right now.'), true);
    else if (w('ems_bus') === false) this._say(t('The device is running but receives nothing from the boiler. Is the jack plugged in firmly?'));
    else if (o('low_oil')) this._say(t('Oil is running low: about {n} liters left.', { n: num(o('tank'), 0) }));
    else this._say('');
    const put = (k, b, s = '') => { const e = this.$(`.row [data-e=${k}]`); e.querySelector('b').textContent = b; e.querySelector('small').textContent = s; };
    const deg = (k, s) => put('values_' + k, w(k) == null ? '–' : `${num(w(k), d.values[k].decimals)} °C`, s);
    deg('hot_water_temperature', w('hot_water_target_temperature') != null ? t('Target {n} °C', { n: num(w('hot_water_target_temperature'), 0) }) : ''); deg('outdoor_temperature');
    deg('exhaust_temperature', w('fan') == null ? '' : w('fan') ? t('Fan running') : t('Fan stopped')); deg('flow_target_circuit_1', w('room_target_circuit_1') != null ? t('Room target {n} °C', { n: num(w('room_target_circuit_1'), 1, 0) }) : '');
    put('oil_days_left', o('days_left') == null ? '–' : `${num(o('days_left'), 0)} ${t('days')}`, o('tank') == null ? t('Tank level missing') : o('fill_level') != null ? t('Tank {n} % full', { n: num(o('fill_level'), 0) }) : '');
    put('oil_month', o('month') == null ? '–' : `${num(o('month'), 0)} L`, o('month_cost') != null ? t('about {n}', { n: euro(o('month_cost')) }) : '');
    put('oil_average', o('average') == null ? '–' : `${num(o('average'), 1)} L`, t('Average of the last 14 days'));
    const mk = this.$('[data-e=oil_market_price]'); mk.hidden = !d?.oil.market_price; put('oil_market_price', o('market_price') == null ? '–' : euro(o('market_price')), t('per liter, German average'));
    this.$('#running').innerHTML = RUNNING.filter(k => d?.values[k]).map(k => `<li data-e="values_${k}" class="${w(k) ? 'on' : ''}"><span>${esc(t(d.values[k].name))}</span><span>${w(k) == null ? '–' : w(k) ? t('on') : t('off')}</span></li>`).join('') || `<li><span>${t('No data')}</span></li>`;
    if (before !== v.id) this._load();
  }
  async _load() {
    const v = this._view; if (!v?.ok) return;
    const get = what => this._hass.callWS({ type: 'brennerio/history', entry: v.id, what });
    try { const [curve, runs, days] = await Promise.all([get('boiler'), get('runs'), get('days')]); if (this._view?.id !== v.id || !this.isConnected) return; this._curve(this.$('#d-boiler'), curve, runs); this._bars(this.$('#d-oil'), days); }
    catch { if (!this._charts.size) for (const i of ['#d-boiler', '#d-oil']) this.$(i).innerHTML = `<p class="empty">${t('The history cannot be reached right now.')}</p>`; }
  }
  _curve(el, { from, to, points }, runs) {
    const known = points.filter(p => p[1] != null);
    if (!known.length) { this._charts.delete(el); el.innerHTML = `<p class="empty">${t('No values from the last 24 hours yet.')}</p>`; return; }
    this._chart(el, B => {
      const H = 260, l = 40, r = 10, o = 12, u = 46, st = steps(Math.min(...known.map(p => p[1])), Math.max(...known.map(p => p[1]), Math.min(...known.map(p => p[1])) + 1)), min = st[0], max = st.at(-1);
      const X = ts => l + (ts - from) / (to - from) * (B - l - r), Y = v => o + (max - v) / (max - min) * (H - o - u);
      let d = '', gap = true; for (const p of points) { if (p[1] == null) gap = true; else { d += `${gap ? 'M' : 'L'}${X(p[0]).toFixed(1)} ${Y(p[1]).toFixed(1)}`; gap = false; } }
      const marks = [], s = B < 520 ? 6 : B < 900 ? 4 : 2, at = new Date(from * 1000); at.setMinutes(0, 0, 0); for (; at / 1000 < to; at.setHours(at.getHours() + 1)) if (at / 1000 > from && at.getHours() % s === 0) marks.push(at / 1000);
      el.innerHTML = `<svg viewBox="0 0 ${B} ${H}" height="${H}" role="img" aria-label="${t('Boiler temperature over the last 24 hours, between {a} and {b} degrees', { a: num(Math.min(...known.map(p => p[1]))), b: num(Math.max(...known.map(p => p[1]))) })}">${st.map(v => `<line class="grid" x1="${l}" x2="${B - r}" y1="${Y(v)}" y2="${Y(v)}"/><text x="${l - 8}" y="${Y(v) + 4}" text-anchor="end">${num(v, axisDecimals(st))}</text>`).join('')}${marks.map(m => X(m) > l + 16 && X(m) < B - 24 ? `<text x="${X(m)}" y="${H - 4}" text-anchor="middle">${clock(m)}</text>` : '').join('')}${runs.map(x => `<rect class="run" x="${X(Math.max(from, x.start))}" y="${H - 38}" width="${Math.max(1.5, X(x.end || to) - X(Math.max(from, x.start)))}" height="8" rx="2"/>`).join('')}<path class="curve" d="${d}"/><g class="pointer"></g></svg><div class="tip" hidden></div>`;
      const svg = el.querySelector('svg'), tip = el.querySelector('.tip'), v = el.querySelector('.pointer');
      svg.onpointermove = svg.onpointerdown = e => {
        const q = from + (e.clientX - svg.getBoundingClientRect().left - l) / (B - l - r) * (to - from), p = known.reduce((a, b) => Math.abs(b[0] - q) < Math.abs(a[0] - q) ? b : a), x = X(p[0]);
        v.innerHTML = `<line class="thread" x1="${x}" x2="${x}" y1="${o}" y2="${H - u}"/><circle class="knot" cx="${x}" cy="${Y(p[1])}" r="5"/>`;
        tip.innerHTML = `<b>${num(p[1])} °C</b>${t(runs.some(f => f.start <= p[0] + 300 && (f.end || to) >= p[0]) ? '{time}, burner on' : '{time}, burner off', { time: clock(p[0]) })}`; tip.hidden = false; const b = tip.offsetWidth / 2; tip.style.left = Math.max(b, Math.min(B - b, x)) + 'px';
      };
      svg.onpointerleave = () => { tip.hidden = true; v.innerHTML = ''; };
    });
  }
  _bars(el, days) {
    if (!days.some(x => x.liters > 0)) { this._charts.delete(el); el.innerHTML = `<p class="empty">${t('No consumption recorded yet.')}</p>`; return; }
    this._chart(el, B => {
      const H = 240, l = 36, o = 14, u = 28, st = steps(0, Math.max(...days.map(x => x.liters), .5)), max = st.at(-1), s = (B - l) / days.length, b = Math.min(36, s - 3), Y = v => o + (max - v) / max * (H - o - u), every = Math.ceil(days.length / Math.floor((B - l) / 52)), n = days.length - 1;
      el.innerHTML = `<svg viewBox="0 0 ${B} ${H}" height="${H}" role="img" aria-label="${t('Oil used per day in liters')}">${st.map(v => `<line class="grid" x1="${l}" x2="${B}" y1="${Y(v)}" y2="${Y(v)}"/><text x="${l - 8}" y="${Y(v) + 4}" text-anchor="end">${num(v, axisDecimals(st))}</text>`).join('')}${days.map((x, i) => { const x0 = l + i * s + (s - b) / 2, y = Y(x.liters), h = Y(0) - y, q = Math.min(4, h, b / 2); return (h > 0 ? `<path class="column${i === n ? ' light' : ''}" d="M${x0} ${Y(0)}V${y + q}q0-${q} ${q}-${q}h${b - 2 * q}q${q} 0 ${q} ${q}V${Y(0)}z"/>` : '') + ((n - i) % every === 0 ? `<text x="${Math.min(l + i * s + s / 2, B - 16)}" y="${H - 6}" text-anchor="middle">${dayDate(x.day).toLocaleDateString(locale, { day: 'numeric', month: 'numeric' })}</text>` : ''); }).join('')}</svg><div class="tip" hidden></div>`;
      const svg = el.querySelector('svg'), tip = el.querySelector('.tip');
      svg.onpointermove = svg.onpointerdown = e => { const i = Math.floor((e.clientX - svg.getBoundingClientRect().left - l) / s), x = days[i]; if (!x) return void (tip.hidden = true); tip.innerHTML = `<b>${num(x.liters)} L</b>${i === n ? t('today so far') : dayDate(x.day).toLocaleDateString(locale, { weekday: 'short', day: 'numeric', month: 'long' })}<br>${t('{h} h running, {n} starts', { h: num(x.minutes / 60), n: num(x.starts, 0) })}`; tip.hidden = false; const h = tip.offsetWidth / 2; tip.style.left = Math.max(h, Math.min(B - h, l + i * s + s / 2)) + 'px'; };
      svg.onpointerleave = () => tip.hidden = true;
    });
  }
}

class BrennerCard extends Base {
  setConfig(c) { this._c = c; }
  getCardSize() { return 6; }
  getGridOptions() { return { columns: 12, min_columns: 6 }; }
  static getStubConfig() { return {}; }
  _build() { this.shadowRoot.innerHTML = `<style>${CSS}</style><div class="shell cardonly">${hero()}</div>`; }
  _update() { const a = this._all || []; this._view = a.find(x => x.title === this._c?.device) || a[0]; this._hero(); }
}

if (!customElements.get('brennerio-panel')) {
  customElements.define('brennerio-panel', BrennerPanel); customElements.define('brennerio-card', BrennerCard);
  (window.customCards ||= []).push({ type: 'brennerio-card', name: 'Brenner:IO', description: 'Flame, boiler temperature and tank level' });
}
