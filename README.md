<p align="center">
  <img src="docs/images/banner.en.png" alt="Brenner:IO – your oil boiler, live in Home Assistant">
</p>

<p align="center"><b>English</b> · <a href="README.de.md">Deutsch</a></p>

<p align="center">
  <a href="https://marcelschindel.github.io/brenner-io/"><b>See the demo</b></a> ·
  <a href="docs/compatibility.md">Does my boiler fit?</a> ·
  <a href="#assembly">Assembly</a> ·
  <a href="#installation">Installation</a> ·
  <a href="docs/setup-video.en.mp4">Video</a> ·
  <a href="hardware/enclosure/README.md">Enclosure</a>
</p>

## What is this?

Brenner:IO is a small box next to your oil boiler. It listens to the boiler's EMS bus and brings the values
into Home Assistant and its own web interface. "Brenner" is German for burner. Built for a Buderus Logano plus GB125 with MC110 and RC300.
The **[compatibility list](docs/compatibility.md)** shows which other boilers should work.

- **Read-only.** No transmit pin is connected, so it can neither control nor change anything on the boiler.
- **Stays at home.** The values travel over a network cable, encrypted and without a cloud.
- **Fits the service socket.** A 3.5 mm jack cable is enough, the control unit stays closed.

![Brenner:IO next to the boiler, connected to service socket, network and power supply](docs/images/in-use.en.jpg)

> [!NOTE]
> **As of December 2026:** firmware, web interface and Home Assistant run together on the real Waveshare board, with the built-in simulated boiler. Nothing has been connected to a real boiler yet, and the enclosure has not been printed yet.
> The pictures show the version with a display. It is optional, and the firmware cannot drive it yet.

## Values

| Boiler | Burner | Hot water | Heating circuit and weather |
|---|---|---|---|
| Boiler temperature | Burner on or off | Hot water temperature | Flow target circuit 1 |
| Boiler target temperature | Burner starts | Hot water target temperature | Room target circuit 1 |
| Exhaust temperature | Burner runtime | Hot water heating | Outdoor temperature |
| Boiler pump | Fan, ignition, oil preheater | Circulation pump | |
| Status code, fault | Oil consumption, estimated | | |

With the **[integration](custom_components/brennerio/README.md)**, Home Assistant creates the dashboard by itself (made-up values):

[![Brenner:IO dashboard in Home Assistant](docs/images/homeassistant.en.jpg)](custom_components/brennerio/README.md)

## Hardware

<img src="docs/images/internals.en.jpg" alt="Parts: lid with display, two boards, enclosure" width="380" align="right">

- **Waveshare ESP32-S3-ETH** (RJ45, W5500), powered by a USB-C power supply. PoE only with the additional PoE module.
- **BBQKees EMS interface board V3.1** as a ready-made level shifter. The bus runs at around 10 to 15 V and must **never be connected directly** to the ESP32.
- **EMS service cable** (3.5 mm jack) to the service socket on the front of the control unit
- 3D-printed **[enclosure](hardware/enclosure/README.md)**

| Interface board | ESP32 |
|---|---|
| VCC | 3V3 (not 5 V, not 3V3_EN) |
| GND | GND |
| RX | IO16 |
| TX | do not connect |

Everything you need to order is in the **[shopping list](docs/shopping-list.md)**.

<br clear="right">

<details>
<summary><b>Alternatives to the interface board</b></summary>

- Solder it yourself: [build guide as PDF](docs/build-guide.en.pdf), [parts](docs/shopping-list-diy.md),
  plans: [schematic](hardware/schematic.svg), [component side](hardware/assembly.svg), [solder side](hardware/solder_side.svg)
- [Custom board](hardware/pcb/README.md) with galvanic isolation, assembled by AISLER for around €335 for a single piece (12/2026)

Both have only been simulated and never been built.

</details>

## Assembly

<table>
<tr>
<td align="center" width="25%"><img src="docs/images/step-1.jpg" alt="Step 1: print the enclosure"><br><b>1. Print the enclosure</b><br><sub>PETG, no supports</sub></td>
<td align="center" width="25%"><img src="docs/images/step-2.jpg" alt="Step 2: melt in the inserts"><br><b>2. Melt in the inserts</b><br><sub>10 × M3, 220 to 250 °C</sub></td>
<td align="center" width="25%"><img src="docs/images/step-3.jpg" alt="Step 3: solder five pins"><br><b>3. Solder five pins</b><br><sub>IO16, GND, IO17, IO21, 3V3</sub></td>
<td align="center" width="25%"><img src="docs/images/step-4.jpg" alt="Step 4: insert the boards"><br><b>4. Insert the boards</b><br><sub>screw and clamp</sub></td>
</tr>
<tr>
<td align="center" width="25%"><img src="docs/images/step-5.jpg" alt="Step 5: plug in the wires"><br><b>5. Plug in the wires</b><br><sub>never to 5 V</sub></td>
<td align="center" width="25%"><img src="docs/images/step-6.en.jpg" alt="Step 6: flash the firmware"><br><b>6. Flash the firmware</b><br><sub>once over USB</sub></td>
<td align="center" width="25%"><img src="docs/images/step-7.jpg" alt="Step 7: close the lid"><br><b>7. Close the lid</b><br><sub>four M3 screws</sub></td>
<td align="center" width="25%"><img src="docs/images/step-8.jpg" alt="Step 8: connect it"><br><b>8. Connect it</b><br><sub>jack, LAN, power supply</sub></td>
</tr>
</table>

All steps in motion: **[setup video](docs/setup-video.en.mp4)** (2 minutes, no sound).

> [!WARNING]
> Read **[Wiring](docs/wiring.md)** with its safety notes before connecting anything.
> There is also 230 V inside the control unit. Have the connection to the boiler checked by a qualified electrician.

## Installation

Everything runs through the web interface, a Docker container in your home network. It builds the firmware, flashes it over USB and connects Home Assistant if you like.

    git clone https://github.com/MarcelSchindel/brenner-io
    cd brenner-io
    docker compose up -d --build

Then open `https://<address of the server>:8443` with Chrome or Edge, confirm the certificate warning once and follow the four steps under "Setup". Flashing over USB needs https, `http://<address of the server>:8080` is enough for everything else. More in the **[guide to the web interface](webui/README.md)**.

[![Brenner:IO web interface with made-up demo values](docs/images/webui.en.jpg)](https://marcelschindel.github.io/brenner-io/)

<details>
<summary><b>With ESPHome only, without the container</b></summary>

1. Copy the entries from `secrets.yaml.example` into your ESPHome `secrets.yaml`.
2. Create a new device in ESPHome and paste the content of `brennerio.yaml`. ESPHome loads the components and sensors from this repository.
3. Enter the value for `oil_liters_per_hour` (service report: kg/h divided by 0.84).
4. Flash it over USB the first time, over the network after that.

</details>

## Testing without a boiler

Build the firmware with "Test with made-up values", and the Waveshare board simulates a boiler for itself. Network, web interface and Home Assistant can be checked that way before anything is connected.

### With an M5Stack Atom Lite

`brennerio-test.yaml` simulates the boiler and decodes the telegrams over a real UART.
Install it as described under "With ESPHome only", just with this file. Connect nothing but USB. A separate device "Brenner:IO TEST" appears in Home Assistant.

- `EMS bus` connects after a few seconds, `Receive errors` stays unknown or 0.
- Outdoor temperature -3.5 °C, hot water 47.8 °C, room target 21.0 °C, the status code switches between `-H` and `0Y`.
- The boiler temperature swings between about 48 and 62 °C, the burner cycles every few minutes.
- Switch `Simulate fault`: `Fault` shows `6A 577 (class 10)`, the burner turns off.
- Switch `Simulate bus failure`: after 60 seconds `EMS bus` is disconnected, the readings become unknown.

This does not test the level shifter, LAN or the real telegrams of your boiler.

## If nothing arrives

- `EMS bus` stays disconnected: try `inverted: true`, then check the wiring.
- `Receive errors` keeps rising: the level shifter or the cable is disturbed.
- `log_telegrams: true` shows all telegrams in the log.

## Notes

- "Estimated oil consumption" is burner runtime times flow rate since the boiler was commissioned.
  For daily or monthly values in Home Assistant, add a utility meter helper for it, or use the integration.
- Fault text and oil preheater are based on observations by others on a GB125, not on manufacturer information.
  Do not use them for safety functions.

## What is where?

| Folder | Content |
|---|---|
| `brennerio.yaml` | configuration for the device |
| `brennerio-test.yaml` | test setup with a simulated boiler |
| `components/` | ESPHome components for reading and simulating |
| `packages/` | sensors for Home Assistant |
| `custom_components/brennerio/` | [integration for Home Assistant](custom_components/brennerio/README.md) with a ready-made dashboard |
| `webui/`, `compose.yaml` | web interface as a Docker container |
| `hardware/` | print files, board, soldering plans |
| `docs/` | guides, shopping lists, compatibility, pictures, video |

## Testing the decoder

    cd test
    g++ -std=c++17 -I../components/ems_reader -I../components/ems_simulator test_decoder.cpp ../components/*/ems_decoder.cpp ../components/*/boiler_model.cpp -o t && ./t

## License

[MIT](LICENSE). Included third-party parts keep their own licenses: Poppins (OFL), esptool-js (Apache-2.0) and the Go packages in `webui/vendor/`.

## Sources for the protocol

- https://github.com/Th3M3/buderus_ems-wiki (recordings of a GB125 with MC110 and RC310)
- https://github.com/emsesp/EMS-ESP32 (reference, no code taken)

---

<p align="center">
  <img src="docs/images/symbol.svg" alt="" width="56"><br>
  <b>Brenner:IO</b> by Marcel Schindel<br>
  <sub>Private project, not affiliated with Buderus, BBQKees, Waveshare or Home Assistant.</sub>
</p>
