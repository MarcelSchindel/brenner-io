<p align="center">
  <img src="docs/images/banner.de.png" alt="Brenner:IO – deine Ölheizung, live in Home Assistant">
</p>

<p align="center"><a href="README.md">English</a> · <b>Deutsch</b></p>

<p align="center">
  <a href="https://marcelschindel.github.io/brenner-io/"><b>Demo ansehen</b></a> ·
  <a href="docs/compatibility.de.md">Passt mein Kessel?</a> ·
  <a href="#aufbau">Aufbau</a> ·
  <a href="#installation">Installation</a> ·
  <a href="docs/setup-video.de.mp4">Video</a> ·
  <a href="hardware/enclosure/README.de.md">Gehäuse</a>
</p>

## Was ist das?

Brenner:IO ist ein kleines Kästchen neben dem Kessel. Es hört auf dem EMS-Bus der Heizung mit und legt die Werte
über ESPHome in Home Assistant an. Gebaut für eine Buderus Logano plus GB125 mit MC110 und RC300.
Welche Kessel sonst passen sollten, steht in der **[Kompatibilitätsliste](docs/compatibility.de.md)**.

- **Liest nur mit.** Es wird kein Sendepin belegt, die Heizung kann damit weder gesteuert noch verstellt werden.
- **Bleibt im Haus.** Die Werte gehen per LAN-Kabel verschlüsselt an Home Assistant, ohne Cloud.
- **Passt in die Servicebuchse.** Ein 3,5-mm-Klinkenkabel genügt, das Regelgerät bleibt zu.

![Brenner:IO neben der Heizung, verbunden mit Servicebuchse, Netzwerk und Netzteil](docs/images/in-use.de.jpg)

> [!NOTE]
> **Stand Dezember 2026:** Firmware, Weboberfläche und Home Assistant laufen zusammen auf dem echten Waveshare-Board, mit der eingebauten simulierten Heizung. An einer echten Heizung hing noch nichts, und das Gehäuse wurde noch nicht gedruckt.
> Die Bilder zeigen die Variante mit Display. Es ist optional, und die Firmware kann es noch nicht ansteuern.

## Werte

| Kessel | Brenner | Warmwasser | Heizkreis und Wetter |
|---|---|---|---|
| Kesseltemperatur | Brenner an oder aus | Warmwassertemperatur | Vorlauf-Soll Heizkreis 1 |
| Kessel-Solltemperatur | Brennerstarts | Warmwasser-Solltemperatur | Raum-Soll Heizkreis 1 |
| Abgastemperatur | Brennerlaufzeit | Warmwasserbereitung | Außentemperatur |
| Kesselkreispumpe | Gebläse, Zündung, Ölvorwärmer | Zirkulationspumpe | |
| Betriebscode, Störung | Ölverbrauch, geschätzt | | |

Mit der **[Integration](custom_components/brennerio/README.de.md)** legt Home Assistant das Dashboard selbst an (erfundene Werte):

[![Dashboard von Brenner:IO in Home Assistant](docs/images/homeassistant.de.jpg)](custom_components/brennerio/README.de.md)

## Hardware

<img src="docs/images/internals.de.jpg" alt="Einzelteile: Deckel mit Anzeige, zwei Platinen, Gehäuse" width="380" align="right">

- **Waveshare ESP32-S3-ETH** (RJ45, W5500), Versorgung über USB-C-Netzteil. PoE nur mit dem zusätzlichen PoE-Modul.
- **BBQKees EMS interface board V3.1** als fertiger Pegelwandler. Der Bus liegt bei etwa 10 bis 15 V und darf **nie direkt** an den ESP32.
- **EMS-Servicekabel** (3,5-mm-Klinke) zur Servicebuchse vorne am Regelgerät
- **[Gehäuse](hardware/enclosure/README.de.md)** aus dem 3D-Drucker

| Interface-Board | ESP32 |
|---|---|
| VCC | 3V3 (nicht 5 V, nicht 3V3_EN) |
| GND | GND |
| RX | IO16 |
| TX | nicht anschließen |

Alles zum Bestellen steht in der **[Einkaufsliste](docs/shopping-list.de.md)**.

<br clear="right">

<details>
<summary><b>Alternativen zum Interface-Board</b></summary>

- Selbst löten: [Bauanleitung als PDF](docs/build-guide.de.pdf), [Teile](docs/shopping-list-diy.de.md),
  Pläne: [Schaltplan](hardware/schematic.svg), [Bauteilseite](hardware/assembly.svg), [Lötseite](hardware/solder_side.svg)
- [Eigene Platine](hardware/pcb/README.de.md) mit galvanischer Trennung, bei AISLER bestückt rund 335 € für ein Stück (12/2026)

Beide sind nur simuliert und nie gebaut worden.

</details>

## Aufbau

<table>
<tr>
<td align="center" width="25%"><img src="docs/images/step-1.jpg" alt="Schritt 1: Gehäuse drucken"><br><b>1. Gehäuse drucken</b><br><sub>PETG, ohne Stützen</sub></td>
<td align="center" width="25%"><img src="docs/images/step-2.jpg" alt="Schritt 2: Gewinde einschmelzen"><br><b>2. Gewinde einschmelzen</b><br><sub>10 × M3, 220 bis 250 °C</sub></td>
<td align="center" width="25%"><img src="docs/images/step-3.jpg" alt="Schritt 3: Fünf Stifte löten"><br><b>3. Fünf Stifte löten</b><br><sub>IO16, GND, IO17, IO21, 3V3</sub></td>
<td align="center" width="25%"><img src="docs/images/step-4.jpg" alt="Schritt 4: Platinen einsetzen"><br><b>4. Platinen einsetzen</b><br><sub>schrauben und klemmen</sub></td>
</tr>
<tr>
<td align="center" width="25%"><img src="docs/images/step-5.jpg" alt="Schritt 5: Kabel stecken"><br><b>5. Kabel stecken</b><br><sub>nie an 5 V</sub></td>
<td align="center" width="25%"><img src="docs/images/step-6.de.jpg" alt="Schritt 6: Firmware aufspielen"><br><b>6. Firmware aufspielen</b><br><sub>einmal per USB</sub></td>
<td align="center" width="25%"><img src="docs/images/step-7.jpg" alt="Schritt 7: Deckel schließen"><br><b>7. Deckel schließen</b><br><sub>vier M3-Schrauben</sub></td>
<td align="center" width="25%"><img src="docs/images/step-8.jpg" alt="Schritt 8: Anschließen"><br><b>8. Anschließen</b><br><sub>Klinke, LAN, Netzteil</sub></td>
</tr>
</table>

Alle Schritte bewegt: **[Setup-Video](docs/setup-video.de.mp4)** (2 Minuten, ohne Ton).

> [!WARNING]
> Vor dem Anklemmen **[Aufbau und Anschluss](docs/wiring.de.md)** mit den Sicherheitshinweisen lesen.
> Im Regelgerät liegen auch 230 V. Den Anschluss an die Heizung prüft eine Elektrofachkraft.

## Installation

Alles läuft über die Weboberfläche, einen Docker-Container im Heimnetz. Sie baut die Firmware, spielt sie per USB auf und verbindet auf Wunsch Home Assistant.

    git clone https://github.com/MarcelSchindel/brenner-io
    cd brenner-io
    docker compose up -d --build

Danach `https://<Adresse des Servers>:8443` mit Chrome oder Edge öffnen, die Zertifikatswarnung einmal bestätigen und den vier Schritten unter „Einrichtung“ folgen. Das Aufspielen per USB braucht https, für alles andere reicht `http://<Adresse des Servers>:8080`. Mehr dazu in der **[Anleitung zur Weboberfläche](webui/README.de.md)**.

[![Weboberfläche von Brenner:IO mit erfundenen Demo-Werten](docs/images/webui.de.jpg)](https://marcelschindel.github.io/brenner-io/)

<details>
<summary><b>Nur mit ESPHome, ohne Container</b></summary>

1. Die Einträge aus `secrets.yaml.example` in die ESPHome-`secrets.yaml` übernehmen.
2. In ESPHome ein neues Gerät anlegen und den Inhalt von `brennerio.yaml` einfügen. Komponenten und Sensoren lädt ESPHome selbst aus dem Repo.
3. Den Wert `oil_liters_per_hour` eintragen (Messprotokoll: kg/h geteilt durch 0,84).
4. Erstes Flashen per USB, danach über das Netzwerk.

</details>

## Testen ohne Heizung

Bau die Firmware mit „Mit erfundenen Werten testen“, dann spielt sich das Waveshare-Board selbst eine Heizung vor. So prüfst du Netzwerk, Oberfläche und Home Assistant, bevor etwas angeschlossen ist.

### Mit einem M5Stack Atom Lite

`brennerio-test.yaml` simuliert die Heizung und wertet die Telegramme über einen echten UART aus.
Installation wie „Nur mit ESPHome“, nur mit dieser Datei. Es wird nur USB angeschlossen. In Home Assistant erscheint ein eigenes Gerät "Brenner:IO TEST".

- `EMS bus` ist nach wenigen Sekunden verbunden, `Receive errors` bleibt unbekannt oder 0.
- Außentemperatur -3,5 °C, Warmwasser 47,8 °C, Raum-Soll 21,0 °C, Betriebscode wechselt zwischen `-H` und `0Y`.
- Die Kesseltemperatur pendelt zwischen etwa 48 und 62 °C, der Brenner taktet im Abstand weniger Minuten.
- Schalter `Simulate fault`: `Fault` zeigt `6A 577 (class 10)`, der Brenner geht aus.
- Schalter `Simulate bus failure`: nach 60 Sekunden ist `EMS bus` getrennt, die Messwerte werden unbekannt.

Nicht getestet werden damit Pegelwandler, LAN und die echten Telegramme deiner Anlage.

## Wenn nichts ankommt

- `EMS bus` bleibt getrennt: `inverted: true` probieren, danach die Verkabelung prüfen.
- `Receive errors` steigt ständig: Pegelwandler oder Leitung ist gestört.
- `log_telegrams: true` zeigt alle Telegramme im Log.

## Hinweise

- „Estimated oil consumption“ ist Brennerlaufzeit mal Durchsatz seit Inbetriebnahme des Kessels.
  Für Tages- oder Monatswerte in Home Assistant einen Verbrauchszähler-Helfer darauf anlegen.
- Die Entitäten der Firmware heißen englisch. Weboberfläche und Integration zeigen sie auf Deutsch an.
- Störungstext und Ölvorwärmer beruhen auf Beobachtungen Dritter an einer GB125, nicht auf Herstellerangaben.
  Für Sicherheitsfunktionen nicht verwenden.

## Was liegt wo?

| Ordner | Inhalt |
|---|---|
| `brennerio.yaml` | Konfiguration für das Gerät |
| `brennerio-test.yaml` | Testaufbau mit simulierter Heizung |
| `components/` | ESPHome-Komponenten zum Mitlesen und Simulieren |
| `packages/` | Sensoren für Home Assistant |
| `custom_components/brennerio/` | [Integration für Home Assistant](custom_components/brennerio/README.de.md) mit fertigem Dashboard |
| `webui/`, `compose.yaml` | Weboberfläche als Docker-Container |
| `hardware/` | Druckdateien, Platine, Lötpläne |
| `docs/` | Anleitungen, Einkaufslisten, Kompatibilität, Bilder, Video |

## Decoder testen

    cd test
    g++ -std=c++17 -I../components/ems_reader -I../components/ems_simulator test_decoder.cpp ../components/*/ems_decoder.cpp ../components/*/boiler_model.cpp -o t && ./t

## Lizenz

[MIT](LICENSE). Enthaltene Teile von Dritten behalten ihre eigene Lizenz: Poppins (OFL), esptool-js (Apache-2.0) und die Go-Pakete in `webui/vendor/`.

## Quellen zum Protokoll

- https://github.com/Th3M3/buderus_ems-wiki (Mitschnitte einer GB125 mit MC110 und RC310)
- https://github.com/emsesp/EMS-ESP32 (Referenz, kein Code übernommen)

---

<p align="center">
  <img src="docs/images/symbol.svg" alt="" width="56"><br>
  <b>Brenner:IO</b> by Marcel Schindel<br>
  <sub>Privates Projekt ohne Verbindung zu Buderus, BBQKees, Waveshare oder Home Assistant.</sub>
</p>
