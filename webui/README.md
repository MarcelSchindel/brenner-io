# Brenner:IO – web interface

**English** · [Deutsch](README.de.md)

![Overview with boiler temperature, burner state, tank and history](../docs/images/webui.en.jpg)

Shows all values live, remembers the history, calculates the oil consumption and sets up the device.
English or German, depending on the browser, can be switched at the top right. **[See the demo in your browser](https://marcelschindel.github.io/brenner-io/)**

A Go program with a built-in interface that talks to the ESP32 directly and encrypted. Home Assistant is not needed, but can run alongside.

## Start

On a computer **in your home network** that can reach the device (Proxmox LXC, NAS, Raspberry Pi):

    git clone https://github.com/MarcelSchindel/brenner-io
    cd brenner-io
    docker compose up -d --build

Then open `http://<address of the server>:8080` and set a password. Different port: `BRENNERIO_PORT=8090 docker compose up -d`.

To try it without a device, click "View demo".

### Updating

    git pull && docker compose up -d --build

Settings and recordings are kept. If the integration has changed as well, Home Assistant offers the update in the Marketplace.

<details>
<summary><b>As an LXC on Proxmox VE</b></summary>

On the Proxmox host. Adjust `local-lvm` and `vmbr0` if yours have other names. 4 GB of memory and 30 GB of space are meant for building the firmware.

```bash
pveam update
T=$(pveam available --section system | awk '/debian-13-standard.*amd64/{print $2}' | tail -1)
pveam download local "$T"
ID=$(pvesh get /cluster/nextid)
pct create $ID local:vztmpl/$T --hostname brennerio-server \
  --unprivileged 1 --features nesting=1,keyctl=1 \
  --cores 4 --memory 4096 --swap 1024 --rootfs local-lvm:30 \
  --net0 name=eth0,bridge=vmbr0,ip=dhcp --onboot 1 --start 1
sleep 15; pct enter $ID
```

Then inside the container:

```bash
apt update && apt install -y curl git
curl -fsSL https://get.docker.com | sh
git clone https://github.com/MarcelSchindel/brenner-io /opt/brenner-io
cd /opt/brenner-io && docker compose up -d --build
```

No password is set, `pct enter <ID>` on the host gets you back in. USB does not have to be passed through, the device is plugged into the PC with the browser.
The container needs a current `lxc-pve` on the host, otherwise Docker stops with "permission denied".

</details>

### Behind a reverse proxy

Works behind Caddy, Traefik and similar proxies without changing anything in the container. Always forward to port 8080
(http), not to 8443 with its self-issued certificate, and use a subdomain of its own.

**Caddy**

```
brennerio.example.com {
    reverse_proxy 192.168.1.20:8080
}
```

**Traefik** (dynamic configuration; adjust the entry point and certificate resolver to your names)

```yaml
http:
  routers:
    brennerio:
      rule: Host(`brennerio.example.com`)
      entryPoints: [websecure]
      service: brennerio
      tls:
        certResolver: letsencrypt
  services:
    brennerio:
      loadBalancer:
        servers:
          - url: http://192.168.1.20:8080
```

Replace `192.168.1.20` with the address of the server running Brenner:IO.

- With a valid certificate, flashing via USB works without a browser warning.
- Home Assistant can keep using `http://<address of the server>:8080`, so it does not depend on the proxy.
- The web interface can change the firmware. Preferably make it reachable only at home or through a VPN.
- If the proxy has a login of its own (e.g. Authelia), `BRENNERIO_NO_LOGIN: "1"` in `compose.yaml` turns off the one of
  Brenner:IO. Port 8080 is then open without a password, so block it for everyone except the proxy and Home Assistant.

## Two variants

In `compose.yaml` under `target`:

| Variant | What it can do | Size |
|---|---|---|
| `full` (default) | everything, also builds the firmware and flashes it over the network | large, because ESPHome is included |
| `slim` | everything except building firmware | around 12 MB |

When building a firmware for the first time, ESPHome downloads its compilers. That takes time and a few GB of space.

## Setup

1. **Firmware:** build it in the web interface, connect the device by USB and LAN, click "Flash via USB" and choose the device in the browser dialog.
   Brenner:IO flashes it, restarts the device, reads its IP address and connects. That makes step 2 unnecessary. Later updates run over the network.
   If the device has already been flashed with `brennerio.yaml`, skip this step.
2. **Connect:** enter the IP address of the device. The API key is the one from step 1, otherwise `brennerio_api_key` from your own `secrets.yaml`.
3. **Oil and tank:** flow rate from the service report (kg/h divided by 0.84), price and tank size.
4. **Home Assistant:** optional, see below.

Names like `brennerio.local` usually do not work from inside the container, so use the IP address and assign it permanently in your router.

### USB in the browser

This only works with Chrome or Edge on a computer, because other browsers have no USB access. The device is plugged into the PC with the browser, not into the server.

Browsers only allow USB on `http://localhost` or over https. If the container runs on another computer, use `https://<address of the server>:8443`.
The browser shows a warning the first time, because the container issues its own certificate. To use your own, put it as PEM together with its key at `/data/certificate.pem`.
Different port: `BRENNERIO_HTTPS_PORT=9443 docker compose up -d`.

If the device does not show up: hold the BOOT button, plug USB in again, let go. Alternatively, download the file and flash it with https://web.esphome.io.

### Device log

If values are missing, open the “Values” page and press “Show log” under “Device log”. You see live what the device reports,
starting with its configuration, and can save it as a file. To also see every telegram from the bus, tick
“Log every telegram” in step 1 under “More options” and flash the firmware again.

### Testing without a device

The dry run shows the whole process from flashing to connecting, without flashing or saving anything. The firmware has to be built once for that.

### Testing without a boiler

With "Test with made-up values", the device simulates a boiler for itself (using the free pin IO21).
The web interface shows a notice as long as this is the case.
For real use, build and flash the firmware again without this option, then use "Delete recording" at the end of the setup page to remove the made-up history.

## Oil consumption

Estimated from burner runtime times flow rate. If the web interface was off, it catches up on the meter reading and spreads it over the days.
If you read the tank level twice (with at least 10 burner hours in between), it suggests the actual flow rate.

## Home Assistant

Under "Setup", step 4. The easiest way is the **[Brenner:IO integration](../custom_components/brennerio/README.md)**: one step, all values, ready-made dashboard.

It also works without the integration, both independently of each other:

- Home Assistant gets the **boiler readings** directly from the device through the ESPHome integration, even when this container is off.
- **Tank level, fill level, days left, consumption, cost, oil price and "Oil running low"** are only known to Brenner:IO, which sends them over MQTT. You need the "Mosquitto broker" app
  and a separate user in Home Assistant. The "Brenner:IO" device creates itself there and disappears when you disconnect.
  "Oil running low" appears once a warning level is set in step 3.

MQTT runs unencrypted over the home network (port 1883). Demo values are never sent to Home Assistant over MQTT.

## Heating oil price

The daily price can be enabled under "Oil". The container then fetches the average German price including its history from HeizOel24 once a day
and shows what filling up costs and how the price compares over the year. It is off by default.
The interface is not officially documented and may change. If it fails, the last price stays and everything else keeps working.

Heating costs are not based on the daily price but on what you paid: when you record a delivery, Brenner:IO mixes the new price with the rest in the tank.

## Data and security

- Everything is in the `data` volume: readings as text files, settings and tank log as JSON. Raw readings are kept for 40 days, hourly and daily values permanently.
- `settings.json` contains the API key and the update password in plain text, so treat backups accordingly.
- Port 8080 is unencrypted, port 8443 uses a self-issued certificate. Only make it reachable from outside through a VPN or a [reverse proxy with HTTPS](#behind-a-reverse-proxy).
- Forgot the password: stop the container, empty the `password` entry in `settings.json`, start it, set a new one immediately.
- `BRENNERIO_NO_LOGIN=1` turns off the login. Only use it behind a login of your own such as Authelia.
- It only reads. It cannot change anything on the boiler.

## Development

    cd webui
    go test ./...
    BRENNERIO_DATA=/tmp/brennerio BRENNERIO_SOURCES=.. go run .

If `esphome` is in the path, building the firmware works too. The online demo is `demo/demo.js`, `demo/build.sh <folder>` puts it together.
Font: Poppins (SIL Open Font License, `ui/fonts/OFL.txt`).
Flashing over USB is done by esptool-js 0.7.1 from Espressif (Apache-2.0, `ui/esptool/`).
`vendor/` contains flynn/noise and golang.org/x/crypto for the encryption.
