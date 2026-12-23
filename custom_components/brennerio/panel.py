"""The dashboard in the sidebar and its data."""

from __future__ import annotations

from pathlib import Path
from typing import Any

import voluptuous as vol

from homeassistant.components import frontend, panel_custom, websocket_api
from homeassistant.components.http import StaticPathConfig
from homeassistant.core import HomeAssistant, callback
from homeassistant.helpers import entity_registry as er
from homeassistant.helpers.dispatcher import async_dispatcher_connect

from .api import BrennerError
from .const import DOMAIN, PANEL_PATH, SIGNAL, STATIC_URL, VERSION

SCRIPT = f"{STATIC_URL}/brennerio.js?v={VERSION}"
HISTORIES: dict[str, tuple[str, dict[str, Any]]] = {
    "boiler": ("history", {"key": "boiler_temperature", "hours": 24, "n": 288}),
    "runs": ("burner-runs", {"hours": 24}),
    "days": ("days", {"n": 14}),
}


async def async_register_files(hass: HomeAssistant) -> None:
    """Serve script and fonts, they contain no data."""
    await hass.http.async_register_static_paths(
        [StaticPathConfig(STATIC_URL, str(Path(__file__).parent / "www"), True)]
    )
    # Makes the card available in other dashboards
    frontend.add_extra_js_url(hass, SCRIPT)
    websocket_api.async_register_command(hass, ws_subscribe)
    websocket_api.async_register_command(hass, ws_history)


async def async_add_panel(hass: HomeAssistant) -> None:
    """Add the dashboard to the sidebar."""
    if PANEL_PATH not in hass.data.get(frontend.DATA_PANELS, {}):
        await panel_custom.async_register_panel(
            hass,
            frontend_url_path=PANEL_PATH,
            webcomponent_name="brennerio-panel",
            sidebar_title="Brenner:IO",
            sidebar_icon="mdi:fire",
            module_url=SCRIPT,
        )


@callback
def async_drop_panel(hass: HomeAssistant) -> None:
    """Remove the dashboard from the sidebar."""
    frontend.async_remove_panel(hass, PANEL_PATH, warn_if_unknown=False)


@callback
def _snapshot(hass: HomeAssistant) -> list[dict[str, Any]]:
    registry, out = er.async_get(hass), []
    for entry in hass.config_entries.async_loaded_entries(DOMAIN):
        k = entry.runtime_data
        prefix = f"{k.identifier}_"
        out.append(
            {
                "id": entry.entry_id,
                "title": entry.title,
                "demo": k.is_demo,
                "url": k.brenner.address,
                "ok": k.last_update_success,
                "error": None if k.last_update_success else str(k.last_exception),
                "data": k.data,
                "entities": {
                    e.unique_id.removeprefix(prefix): e.entity_id
                    for e in er.async_entries_for_config_entry(registry, entry.entry_id)
                },
            }
        )
    # The real boiler first
    return sorted(out, key=lambda x: x["demo"])


@websocket_api.websocket_command({vol.Required("type"): f"{DOMAIN}/subscribe"})
@callback
def ws_subscribe(hass: HomeAssistant, connection: websocket_api.ActiveConnection, msg: dict[str, Any]) -> None:
    """Send the state now and on every change."""

    @callback
    def send() -> None:
        connection.send_message(websocket_api.event_message(msg["id"], _snapshot(hass)))

    connection.subscriptions[msg["id"]] = async_dispatcher_connect(hass, SIGNAL, send)
    connection.send_result(msg["id"])
    send()


@websocket_api.websocket_command(
    {vol.Required("type"): f"{DOMAIN}/history", vol.Required("entry"): str, vol.Required("what"): vol.In(HISTORIES)}
)
@websocket_api.async_response
async def ws_history(hass: HomeAssistant, connection: websocket_api.ActiveConnection, msg: dict[str, Any]) -> None:
    """Fetch history from Brenner:IO, which reaches further back than Home Assistant."""
    for entry in hass.config_entries.async_loaded_entries(DOMAIN):
        if entry.entry_id == msg["entry"]:
            path, params = HISTORIES[msg["what"]]
            try:
                connection.send_result(msg["id"], await entry.runtime_data.brenner.fetch(path, **params))
            except BrennerError as err:
                connection.send_error(msg["id"], "unreachable", str(err))
            return
    connection.send_error(msg["id"], websocket_api.ERR_NOT_FOUND, "Unknown entry")
