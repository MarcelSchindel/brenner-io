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

### Aktualisieren

    git pull && docker compose up -d --build

Einstellungen und Aufzeichnung bleiben erhalten. Hat sich auch die Integration geändert, bietet Home Assistant das Update im Marketplace an.

<details>
<summary><b>Als LXC auf Proxmox VE</b></summary>

Auf dem Proxmox-Host. `local-lvm` und `vmbr0` anpassen, falls sie bei dir anders heißen. 4 GB Speicher und 30 GB Platz sind für den Firmware-Bau gedacht.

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

Danach im Container:

```bash
apt update && apt install -y curl git
curl -fsSL https://get.docker.com | sh
git clone https://github.com/MarcelSchindel/brenner-io /opt/brenner-io
cd /opt/brenner-io && docker compose up -d --build
```

Ein Passwort ist nicht gesetzt, mit `pct enter <ID>` auf dem Host kommst du wieder hinein. USB muss nicht durchgereicht werden, das Gerät steckt am PC mit dem Browser.
Auf dem Host muss `lxc-pve` aktuell sein, sonst bricht Docker mit „permission denied“ ab.

</details>

### Hinter einem Reverse-Proxy

Läuft hinter Caddy, Traefik und ähnlichen Proxys, ohne dass du am Container etwas umstellen musst. Leite immer auf
Port 8080 (http) weiter, nicht auf 8443 mit dem selbst ausgestellten Zertifikat, und nimm eine eigene Subdomain.

**Caddy**

```
brennerio.example.com {
    reverse_proxy 192.168.1.20:8080
}
```

**Traefik** (dynamische Konfiguration; Entrypoint und Certresolver an deine Namen anpassen)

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

Ersetze `192.168.1.20` durch die Adresse des Servers, auf dem Brenner:IO läuft.

- Mit gültigem Zertifikat klappt das Aufspielen per USB ohne Browser-Warnung.
- Home Assistant kann bei `http://<Adresse des Servers>:8080` bleiben und hängt dann nicht vom Proxy ab.
- Über die Weboberfläche lässt sich die Firmware ändern. Mach sie am besten nur im Heimnetz oder per VPN erreichbar.
- Hat der Proxy eine eigene Anmeldung (z. B. Authelia), schaltet `BRENNERIO_NO_LOGIN: "1"` in der `compose.yaml` die von
  Brenner:IO ab. Port 8080 ist dann ohne Passwort offen, sperr ihn also für alle außer dem Proxy und Home Assistant.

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
4. **Home Assistant:** freiwillig, siehe unten.

Namen wie `brennerio.local` funktionieren aus dem Container heraus meist nicht, deshalb die IP-Adresse nehmen und im Router fest vergeben.

### USB im Browser

Das geht nur mit Chrome oder Edge am Rechner, weil andere Browser keinen USB-Zugriff haben. Das Gerät steckt am PC mit dem Browser, nicht am Server.

Browser erlauben USB nur auf `http://localhost` oder über https. Läuft der Container auf einem anderen Rechner, nimm `https://<Adresse des Servers>:8443`.
Beim ersten Mal warnt der Browser, weil der Container sich sein Zertifikat selbst ausstellt. Ein eigenes Zertifikat kommt samt Schlüssel als PEM nach `/data/certificate.pem`.
Anderer Port: `BRENNERIO_HTTPS_PORT=9443 docker compose up -d`.

Taucht das Gerät nicht auf: BOOT-Taste halten, USB neu einstecken, loslassen. Alternativ die Datei herunterladen und über https://web.esphome.io aufspielen.

### Gerätelog

Fehlen Werte, öffne die Seite „Werte“ und drück unter „Gerätelog“ auf „Log anzeigen“. Du siehst live, was das Gerät
meldet, angefangen mit seiner Konfiguration, und kannst es als Datei sichern. Willst du auch jedes Telegramm vom Bus
sehen, setz in Schritt 1 unter „Weitere Einstellungen“ den Haken bei „Jedes Telegramm protokollieren“ und spiel die
Firmware neu auf.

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
- Port 8080 ist unverschlüsselt, Port 8443 nutzt ein selbst ausgestelltes Zertifikat. Von außen nur über VPN oder einen [Reverse-Proxy mit HTTPS](#hinter-einem-reverse-proxy) erreichbar machen.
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
