// Light or dark. Runs before the first paint so nothing flashes.
// Without a choice, the setting of the device applies. Switching back to it follows it again.
(() => {
  const system = matchMedia('(prefers-color-scheme: dark)'), root = document.documentElement;
  let choice = null;
  try { choice = localStorage.getItem('theme'); } catch { /* blocked, then it only lasts until the next reload */ }
  if (choice !== 'light' && choice !== 'dark') choice = null;
  const dark = () => choice ? choice === 'dark' : system.matches;
  const show = () => {
    const d = dark();
    root.dataset.theme = d ? 'dark' : 'light';
    document.querySelector('meta[name=theme-color]').content = d ? '#141d22' : '#f6ead6';
  };
  show();
  system.addEventListener('change', show);
  addEventListener('storage', e => { if (e.key === 'theme') { choice = e.newValue; show(); } });
  addEventListener('DOMContentLoaded', () => {
    document.getElementById('theme').onclick = () => {
      const next = dark() ? 'light' : 'dark';
      choice = (next === 'dark') === system.matches ? null : next;
      try { choice ? localStorage.setItem('theme', choice) : localStorage.removeItem('theme'); } catch { /* see above */ }
      show();
    };
  });
})();
