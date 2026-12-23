# Brenner:IO for Home Assistant

**English** · [Deutsch](README.de.md)

![Brenner:IO dashboard in Home Assistant with made-up demo values](../../docs/images/homeassistant.en.jpg)

Connects Home Assistant to the [Brenner:IO web interface](../../webui/README.md):

- ready-made "Brenner:IO" dashboard in the sidebar, follows light and dark mode, fits on a phone
- all readings as entities, plus tank level, days left, consumption, cost and optionally the heating oil price
- "Boiler fault" and "Oil running low" as warnings for automations
- English and German, depending on the language in Home Assistant
- "Brenner:IO" card for your own dashboards (`type: custom:brennerio-card`)

Neither MQTT nor the ESPHome integration is needed for this. The values come from the Brenner:IO container, so it has to run all the time and be reachable for Home Assistant.
The integration only reads, it cannot change anything.

## Install

**With one click:** [open Brenner:IO in the Marketplace](https://my.home-assistant.io/redirect/hacs_repository/?owner=MarcelSchindel&repository=brenner-io&category=integration) and choose "Install".
Brenner:IO is not in the catalog, so the Marketplace wants to be connected to a GitHub account the first time.

**If the link does not work:** Settings, Marketplace, "Add from link", paste `https://github.com/MarcelSchindel/brenner-io`.
Before Home Assistant 2026.11: HACS, menu at the top right, "Custom repositories", the same address with type "Integration".

**By hand:** copy the folder `custom_components/brennerio` into the `custom_components` folder next to `configuration.yaml`.

Then restart Home Assistant.

## Setup

1. The address and access key are in the Brenner:IO web interface under "Setup", step 4. Click the button there to set it up in Home Assistant.
   Alternatively in Home Assistant: Settings, Devices & services, Add integration, "Brenner:IO".
2. Enter both, done. The dashboard is in the sidebar on the left.

If the web interface is in demo mode, Home Assistant creates a separate "Brenner:IO Demo" device. Made-up values do not end up in the long-term statistics, neither from the demo nor from a device in test mode.
With the real device, add the integration once more and delete the demo.

Requires Home Assistant 2026.3 or newer, tested with 2026.12.3.
