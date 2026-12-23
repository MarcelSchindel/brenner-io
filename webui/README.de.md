# Brenner:IO – Weboberfläche

[English](README.md) · **Deutsch**

![Übersicht mit Kesseltemperatur, Brennerzustand, Tank und Verlauf](../docs/images/webui.de.jpg)

Zeigt alle Werte live, merkt sich den Verlauf, rechnet den Ölverbrauch mit und richtet das Gerät ein.
Deutsch oder Englisch, je nach Browser, umschaltbar oben rechts. **[Demo im Browser ansehen](https://marcelschindel.github.io/brenner-io/)**

Ein Go-Programm mit eingebauter Oberfläche, spricht direkt und verschlüsselt mit dem ESP32. Home Assistant ist nicht nötig, kann aber parallel laufen.

## Starten

Auf einem Rechner **im Heimnetz**, der das Gerät erreicht (Proxmox-LXC, NAS, Raspberry Pi):

    git clone https://github.com/MarcelSchindel/brenner-io
    cd brenner-io
    docker compose up -d --build

Dann `http://<Adresse des Servers>:8080` öffnen und ein Passwort festlegen. Anderer Port: `BRENNERIO_PORT=8090 docker compose up -d`.

Ohne Gerät ausprobieren: auf „Demo ansehen“ klicken.

## Zwei Varianten

In `compose.yaml` unter `target`:

| Variante | Was sie kann | Größe |
|---|---|---|
| `full` (voreingestellt) | alles, baut auch die Firmware und spielt sie übers Netzwerk auf | groß, weil ESPHome enthalten ist |
| `slim` | alles außer Firmware bauen | rund 12 MB |

Beim ersten Bauen einer Firmware lädt ESPHome seine Compiler nach, das braucht Zeit und einige GB Platz.

## Einrichten

1. **Firmware:** in der Oberfläche bauen, Gerät per USB und LAN anstecken, „Per USB aufspielen“ klicken und im Browserfenster das Gerät wählen.
   Brenner:IO spielt auf, startet das Gerät neu, liest dessen IP-Adresse aus und verbindet sich. Schritt 2 entfällt damit. Spätere Updates gehen übers Netzwerk.
   Ist das Gerät schon mit `brennerio.yaml` geflasht, diesen Schritt auslassen.
2. **Verbinden:** IP-Adresse des Geräts eintragen. Der API-Schlüssel ist der aus Schritt 1, sonst `brennerio_api_key` aus der eigenen `secrets.yaml`.
3. **Öl und Tank:** Durchsatz aus dem Messprotokoll (kg/h geteilt durch 0,84), Preis und Tankgröße.

Namen wie `brennerio.local` funktionieren aus dem Container heraus meist nicht, deshalb die IP-Adresse nehmen und im Router fest vergeben.

### USB im Browser

Das geht nur mit Chrome oder Edge am Rechner, weil andere Browser keinen USB-Zugriff haben. Das Gerät steckt am PC mit dem Browser, nicht am Server.

Browser erlauben USB nur auf `http://localhost` oder über https. Läuft der Container auf einem anderen Rechner, nimm `https://<Adresse des Servers>:8443`.
Beim ersten Mal warnt der Browser, weil der Container sich sein Zertifikat selbst ausstellt. Ein eigenes Zertifikat kommt samt Schlüssel als PEM nach `/data/certificate.pem`.
Anderer Port: `BRENNERIO_HTTPS_PORT=9443 docker compose up -d`.

Taucht das Gerät nicht auf: BOOT-Taste halten, USB neu einstecken, loslassen. Alternativ die Datei herunterladen und über https://web.esphome.io aufspielen.

### Testen ohne Gerät

„Probelauf ohne Gerät“ zeigt den ganzen Ablauf vom Aufspielen bis zum Verbinden, ohne etwas aufzuspielen oder zu speichern. Die Firmware muss dafür einmal gebaut sein.

### Testen ohne Heizung

Mit „Mit erfundenen Werten testen“ spielt sich das Gerät selbst eine Heizung vor (über den freien Pin IO21).
Solange das so ist, zeigt die Oberfläche einen Hinweis.
Für den echten Betrieb die Firmware danach ohne diesen Haken neu bauen und aufspielen und dann unten in der Einrichtung mit „Aufzeichnung löschen“ den erfundenen Verlauf entfernen.

## Ölverbrauch

Geschätzt aus Brennerlaufzeit mal Durchsatz. War die Oberfläche aus, holt sie den Zählerstand nach und verteilt ihn auf die Tage.
Wer den Tankstand zweimal abliest (mit mindestens 10 Brennerstunden dazwischen), bekommt den tatsächlichen Durchsatz vorgeschlagen.

## Home Assistant

Unter „Einrichtung“, Schritt 4. Am einfachsten geht es mit der **[Brenner:IO-Integration](../custom_components/brennerio/README.de.md)**: ein Schritt, alle Werte, fertiges Dashboard.

Ohne Integration geht es auch, beides unabhängig voneinander:

- **Messwerte der Heizung** holt sich Home Assistant über die ESPHome-Integration direkt vom Gerät, auch wenn dieser Container aus ist.
- **Tankstand, Füllung, Reichweite, Verbrauch, Kosten, Ölpreis und „Öl wird knapp“** kennt nur Brenner:IO und schickt sie über MQTT. Nötig sind die App „Mosquitto broker“
  und ein eigener Benutzer in Home Assistant. Das Gerät „Brenner:IO“ legt sich dort selbst an und verschwindet beim Trennen wieder.
  „Öl wird knapp“ erscheint, sobald in Schritt 3 eine Warnmenge eingetragen ist.

MQTT läuft unverschlüsselt über das Heimnetz (Port 1883). Demo-Werte werden nie über MQTT an Home Assistant geschickt.

## Heizölpreis

Unter „Öl“ lässt sich der Tagespreis einschalten. Dann holt der Container einmal am Tag den deutschen Durchschnittspreis samt Verlauf von HeizOel24
und zeigt, was Volltanken kostet und wie der Preis im Jahresvergleich steht. Voreingestellt ist es aus.
Die Schnittstelle ist nicht offiziell dokumentiert und kann sich ändern. Fällt sie aus, bleibt der letzte Preis stehen, alles andere läuft weiter.

Die Heizkosten rechnen nicht mit dem Tagespreis, sondern mit dem bezahlten: Beim Eintragen einer Lieferung mischt Brenner:IO den neuen Preis mit dem Rest im Tank.

## Daten und Sicherheit

- Alles liegt im Volume `data`: Messwerte als Textdateien, Einstellungen und Tankbuch als JSON. Einzelwerte bleiben 40 Tage, Stunden- und Tageswerte dauerhaft.
- In `settings.json` stehen API-Schlüssel und Update-Passwort im Klartext, Backups also entsprechend behandeln.
- Port 8080 ist unverschlüsselt, Port 8443 nutzt ein selbst ausgestelltes Zertifikat. Von außen nur über VPN oder einen Reverse-Proxy mit HTTPS erreichbar machen.
- Passwort vergessen: Container stoppen, in `settings.json` den Eintrag `password` leeren, starten, sofort neu festlegen.
- `BRENNERIO_NO_LOGIN=1` schaltet die Anmeldung ab. Nur hinter einer eigenen Anmeldung wie Authelia verwenden.
- Sie liest nur. Die Heizung verstellen kann sie nicht.

## Entwickeln

    cd webui
    go test ./...
    BRENNERIO_DATA=/tmp/brennerio BRENNERIO_SOURCES=.. go run .

Ist `esphome` im Pfad, geht damit auch das Bauen der Firmware. Die Online-Demo ist `demo/demo.js`, `demo/build.sh <Ordner>` setzt sie zusammen.
Schrift: Poppins (SIL Open Font License, `ui/fonts/OFL.txt`).
Das Aufspielen per USB übernimmt esptool-js 0.7.1 von Espressif (Apache-2.0, `ui/esptool/`).
Unter `vendor/` liegen flynn/noise und golang.org/x/crypto für die Verschlüsselung.
