# Brenner:IO für Home Assistant

[English](README.md) · **Deutsch**

![Dashboard von Brenner:IO in Home Assistant, mit erfundenen Demo-Werten](../../docs/images/homeassistant.de.jpg)

Verbindet Home Assistant mit der [Weboberfläche von Brenner:IO](../../webui/README.de.md):

- fertiges Dashboard „Brenner:IO“ in der Seitenleiste, folgt hell und dunkel, passt aufs Handy
- alle Messwerte als Entitäten, dazu Tankstand, Reichweite, Verbrauch, Kosten und auf Wunsch der Heizölpreis
- „Heizung gestört“ und „Öl wird knapp“ als Warnungen für Automationen
- Deutsch und Englisch, je nach Sprache in Home Assistant
- Karte „Brenner:IO“ für eigene Dashboards (`type: custom:brennerio-card`)

MQTT und die ESPHome-Integration sind dafür nicht nötig. Die Werte laufen über den Brenner:IO-Container, er muss also durchgehend laufen und für Home Assistant erreichbar sein.
Die Integration liest nur, verstellen kann sie nichts.

## Installieren

**Mit einem Klick:** [Brenner:IO im Marketplace öffnen](https://my.home-assistant.io/redirect/hacs_repository/?owner=MarcelSchindel&repository=brenner-io&category=integration) und „Installieren“ wählen.
Brenner:IO steht nicht im Katalog, deshalb will der Marketplace beim ersten Mal mit einem GitHub-Konto verbunden werden.

**Klappt der Link nicht:** Einstellungen, Marketplace, „Über Link hinzufügen“, `https://github.com/MarcelSchindel/brenner-io` einsetzen.
Vor Home Assistant 2026.11: HACS, Menü oben rechts, „Benutzerdefinierte Repositories“, dieselbe Adresse mit Typ „Integration“.

**Von Hand:** den Ordner `custom_components/brennerio` in den Ordner `custom_components` neben der `configuration.yaml` kopieren.

Danach Home Assistant neu starten.

## Einrichten

1. In der Brenner:IO-Oberfläche unter „Einrichtung“, Schritt 4, stehen Adresse und Zugangsschlüssel. Dort auf „In Home Assistant einrichten“ klicken.
   Alternativ in Home Assistant: Einstellungen, Geräte & Dienste, Integration hinzufügen, „Brenner:IO“.
2. Beides einsetzen, fertig. Das Dashboard steht links in der Seitenleiste.

Läuft die Oberfläche im Demo-Modus, legt Home Assistant ein eigenes Gerät „Brenner:IO Demo“ an. Erfundene Werte landen nicht in der Langzeitstatistik, weder aus der Demo noch von einem Gerät im Testbetrieb.
Mit dem echten Gerät die Integration noch einmal hinzufügen und die Demo löschen.

Benötigt Home Assistant 2026.3 oder neuer, getestet mit 2026.12.3.
