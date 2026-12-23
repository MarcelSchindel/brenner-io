"""Brenner:IO, your oil boiler in Home Assistant."""

from __future__ import annotations

from homeassistant.const import Platform
from homeassistant.core import HomeAssistant, callback
from homeassistant.helpers import config_validation as cv
from homeassistant.helpers.dispatcher import async_dispatcher_send
from homeassistant.helpers.typing import ConfigType

from .const import DOMAIN, SIGNAL
from .coordinator import BrennerConfigEntry, BrennerCoordinator
from .panel import async_register_files, async_add_panel, async_drop_panel

CONFIG_SCHEMA = cv.config_entry_only_config_schema(DOMAIN)
PLATFORMS = [Platform.BINARY_SENSOR, Platform.SENSOR]


async def async_setup(hass: HomeAssistant, config: ConfigType) -> bool:
    """Files and commands for the dashboard, once per start."""
    await async_register_files(hass)
    return True


async def async_setup_entry(hass: HomeAssistant, entry: BrennerConfigEntry) -> bool:
    """Set up a web interface."""
    coordinator = BrennerCoordinator(hass, entry)
    await coordinator.async_config_entry_first_refresh()
    entry.runtime_data = coordinator
    await hass.config_entries.async_forward_entry_setups(entry, PLATFORMS)

    @callback
    def notify() -> None:
        async_dispatcher_send(hass, SIGNAL)

    entry.async_on_unload(coordinator.async_add_listener(notify))
    await async_add_panel(hass)
    notify()
    return True


async def async_unload_entry(hass: HomeAssistant, entry: BrennerConfigEntry) -> bool:
    """Remove a web interface, the last one takes the dashboard with it."""
    if ok := await hass.config_entries.async_unload_platforms(entry, PLATFORMS):
        if not [e for e in hass.config_entries.async_loaded_entries(DOMAIN) if e.entry_id != entry.entry_id]:
            async_drop_panel(hass)
        async_dispatcher_send(hass, SIGNAL)
    return ok
