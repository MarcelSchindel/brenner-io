// Flashing via USB straight from the browser (Web Serial, only Chrome and Edge on a computer).
// esptool-js by Espressif speaks the protocol of the chip (Apache-2.0, see esptool/LICENSE.txt).
import { tr } from './i18n.js';

const sleep = ms => new Promise(r => setTimeout(r, ms));
// Espressif itself and the common USB converters CH34x and CP210x
const PORTS = [{ usbVendorId: 0x303a }, { usbVendorId: 0x1a86 }, { usbVendorId: 0x10c4 }];

export async function choose() {
  try { return await navigator.serial.requestPort({ filters: PORTS }); } catch (e) {
    if (e.name === 'NotFoundError') throw new Error(tr('No device selected. If it is not in the list: hold the BOOT button on the device, plug USB in again, let go. And use a data cable, not a charging cable.'));
    throw e;
  }
}

const portBusy = () => new Error(tr('The USB port is in use. Close other programs and tabs that use it, for example web.esphome.io, and try again.'));
const closePort = async port => { try { await port.close(); } catch { /* already closed */ } };

// Writes the whole image starting at address 0
export async function write(port, data, md5, { log, progress }) {
  const { ESPLoader, Transport } = await import('./esptool/esptool.js');
  const remove = new Transport(port, false);
  const terminal = { clean() { }, writeLine: log, write: log };
  const loader = new ESPLoader({ transport: remove, baudrate: 460800, terminal });
  try {
    try {
      // Instead of loader.main(): on the S3 that reads a register only the original ESP32 has, which can crash the chip
      await loader.detectChip(); loader.chip.getChipRevision = undefined;
      if (loader.chip.CHIP_NAME === 'ESP32-S3') { await loader.chip.postConnect?.(loader); await loader.runStub(); await loader.changeBaud(); }
    } catch (e) {
      if (/open|lost/i.test(e.message) && !port.readable) throw portBusy();
      log(String(e.message)); throw new Error(tr('The device does not respond. Hold the BOOT button, plug USB in again, let go and try once more.'));
    }
    if (loader.chip.CHIP_NAME !== 'ESP32-S3') throw new Error(tr('This is an {x}. The firmware only fits the Waveshare ESP32-S3-ETH.', { x: loader.chip.CHIP_NAME }));
    const space = parseInt(await loader.detectFlashSize());
    if (space < 16) throw new Error(tr('This device has only {x} MB of flash. The firmware is built for the Waveshare ESP32-S3-ETH with 16 MB.', { x: space }));
    try {
      await loader.writeFlash({
        fileArray: [{ data: data, address: 0 }], flashMode: 'keep', flashFreq: 'keep', flashSize: 'keep', eraseAll: false, compress: true,
        reportProgress: (_, n, from) => progress(n / from), ...(md5 && data.length % 4 === 0 ? { calculateMD5Hash: () => md5 } : {}),
      });
    } catch (e) { log(String(e.message)); throw new Error(tr('Flashing was interrupted. Plug the device in again and retry. This does not break anything.')); }
  } finally { try { await remove.disconnect(); } catch { await closePort(port); } }
}

// After the restart the device sometimes re-registers with the computer
async function reopen(port, info, signal) {
  for (let i = 0; i < 40 && !signal.aborted; i++) {
    const present = (await navigator.serial.getPorts()).filter(p => p === port || (p.getInfo().usbVendorId === info.usbVendorId && p.getInfo().usbProductId === info.usbProductId));
    for (const p of present) try { await p.open({ baudRate: 115200 }); return p; } catch { /* not ready yet */ }
    await sleep(300);
  }
  throw signal.aborted ? new Error(tr('Cancelled')) : portBusy();
}

// Restarts the device and follows its log until the IP address appears
export async function address(port, { log, headline, signal }) {
  const info = port.getInfo(), begin = Date.now(), text = new TextDecoder(); let restart = true, rest = '', heard = false, lastSaid = '';
  const say = s => { if (s !== lastSaid) headline(lastSaid = s); };
  while (!signal.aborted && Date.now() - begin < 180000) {
    port = await reopen(port, info, signal);
    let reader, clock;
    try {
      if (restart) {
        restart = false;
        await port.setSignals({ dataTerminalReady: false, requestToSend: true }); await sleep(120); await port.setSignals({ dataTerminalReady: false, requestToSend: false });
      }
      reader = port.readable.getReader();
      clock = setInterval(() => {
        const s = (Date.now() - begin) / 1000;
        if (signal.aborted || s > 180) reader.cancel().catch(() => { });
        else if (!heard && s > 12) say(tr('Nothing received yet. Press the RESET button on the device once.'));
        else if (heard && s > 25) say(tr('The device is running but has no address yet. Is the network cable plugged in and connected to your router or switch?'));
      }, 500);
      for (; ;) {
        const { value, done } = await reader.read(); if (done) break;
        heard = true; rest += text.decode(value, { stream: true });
        const lines = rest.split('\n'); rest = lines.pop().slice(-2000);
        for (let z of lines) {
          z = z.replace(/\x1b\[[0-9;]*m/g, '').trimEnd(); if (z) log(z);
          const ip = z.match(/IP Address: (\d+\.\d+\.\d+\.\d+)/)?.[1];
          if (ip && ip !== '0.0.0.0') return ip;
        }
      }
    } catch { /* port is gone, reopen it in a moment */ } finally {
      clearInterval(clock); try { await reader?.cancel(); } catch { /* already gone */ } try { reader?.releaseLock(); } catch { /* already gone */ } await closePort(port);
    }
    await sleep(300);
  }
  throw new Error(signal.aborted ? tr('Cancelled') : heard ? tr('The device did not get an address. Check the network cable, then click “Get address via USB” in step 2.') : tr('Nothing was received from the device. Enter its IP address from your router in step 2.'));
}

// Dry run without a device: same steps, same interface, but nothing really happens
export const dryRun = {
  choose: async () => { await sleep(1200); return null; },
  write: async (_, data, __, { log, progress }) => {
    log(tr('Dry run, no device involved')); await sleep(900); log('Detecting chip type... ESP32-S3');
    for (let i = 0; i <= 50; i++) { progress(i / 50); if (i % 5 === 0) log(`Writing... (${i * 2}%)`); await sleep(110); }
    log('Hash of data verified.'); await sleep(400);
  },
  address: async (_, { log, signal }) => {
    for (const z of ['Running through setup()', 'Starting connection', 'Connected', ('  IP Address: ' + tr('(a real device shows its address here)'))]) { await sleep(800); if (signal.aborted) throw new Error(tr('Cancelled')); log(z); }
    return tr('A real device shows its IP address here.');
  },
};
