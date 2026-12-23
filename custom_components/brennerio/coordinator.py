"""Fetch the state every ten seconds."""

from __future__ import annotations

import logging
from typing import Any

from homeassistant.config_entries import ConfigEntry
from homeassistant.const import CONF_TOKEN, CONF_URL
from homeassistant.core import HomeAssistant
from homeassistant.exceptions import ConfigEntryAuthFailed
from homeassistant.helpers.aiohttp_client import async_get_clientsession
from homeassistant.helpers.update_coordinator import DataUpdateCoordinator, UpdateFailed

from .api import BrennerClient, BrennerError, BrennerAuthError
from .const import UPDATE_INTERVAL, DOMAIN

_LOGGER = logging.getLogger(__name__)

type BrennerConfigEntry = ConfigEntry[BrennerCoordinator]


class BrennerCoordinator(DataUpdateCoordinator[dict[str, Any]]):
    """State of the web interface."""

    config_entry: BrennerConfigEntry

    def __init__(self, hass: HomeAssistant, entry: BrennerConfigEntry) -> None:
        super().__init__(hass, _LOGGER, config_entry=entry, name=DOMAIN, update_interval=UPDATE_INTERVAL)
        self.brenner = BrennerClient(async_get_clientsession(hass), entry.data[CONF_URL], entry.data[CONF_TOKEN])
        self.is_demo: bool = entry.data["demo"]

    @property
    def identifier(self) -> str:
        """Unique identifier, demo and real boiler stay separate."""
        return self.config_entry.unique_id or self.config_entry.entry_id

    @property
    def online(self) -> bool:
        """Are values coming in from the boiler?"""
        return self.last_update_success and self.data["connection"]["state"] in ("connected", "demo")

    async def _async_update_data(self) -> dict[str, Any]:
        try:
            data = await self.brenner.state()
        except BrennerAuthError as err:
            raise ConfigEntryAuthFailed(str(err)) from err
        except BrennerError as err:
            raise UpdateFailed(str(err)) from err
        # Made-up and real values must never mix in the same entities
        if (data["mode"] == "demo") != self.is_demo:
            raise UpdateFailed(
                "The web interface now shows the real boiler. Add Brenner:IO again and delete the demo"
                if self.is_demo
                else "The web interface is in demo mode or not set up"
            )
        return data
