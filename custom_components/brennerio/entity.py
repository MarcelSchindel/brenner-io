"""Shared by all entities."""

from __future__ import annotations

from collections.abc import Callable
from typing import Any

from homeassistant.core import callback
from homeassistant.helpers.device_registry import DeviceInfo
from homeassistant.helpers.entity import Entity
from homeassistant.helpers.entity_platform import AddConfigEntryEntitiesCallback
from homeassistant.helpers.update_coordinator import CoordinatorEntity

from .const import DOMAIN, TRANSLATED
from .coordinator import BrennerConfigEntry, BrennerCoordinator


class BrennerEntity(CoordinatorEntity[BrennerCoordinator]):
    """A value, either from the boiler (values) or calculated (oil)."""

    _attr_has_entity_name = True

    def __init__(self, coordinator: BrennerCoordinator, group: str, key: str) -> None:
        super().__init__(coordinator)
        self._group, self._key = group, key
        self._attr_unique_id = f"{coordinator.identifier}_{group}_{key}"
        if key in TRANSLATED:
            self._attr_translation_key = key
        else:
            # Additional sensors in the firmware keep the name they have there
            self._attr_name = self.value["name"]
        self._attr_device_info = DeviceInfo(
            identifiers={(DOMAIN, coordinator.identifier)},
            name=coordinator.config_entry.title,
            manufacturer="Marcel Schindel",
            model="Demo with made-up values" if coordinator.is_demo else "Oil boiler",
            sw_version=coordinator.data["version"],
            configuration_url=coordinator.brenner.address,
        )

    @property
    def value(self) -> dict[str, Any]:
        """The item from the last response."""
        return self.coordinator.data[self._group].get(self._key) or {}

    @property
    def available(self) -> bool:
        """Boiler values need a connection to the device, the tank level stays known."""
        if not self.value:
            return False
        return self.coordinator.online if self._group == "values" else self.coordinator.last_update_success


@callback
def add_when_available(
    entry: BrennerConfigEntry,
    async_add: AddConfigEntryEntitiesCallback,
    build: Callable[[BrennerCoordinator, str, str, dict[str, Any]], Entity | None],
) -> None:
    """Add entities, including those that only show up later."""
    coordinator, known = entry.runtime_data, set()

    @callback
    def check() -> None:
        notify = []
        if not coordinator.last_update_success:
            return
        for group in ("values", "oil"):
            for key, value in coordinator.data[group].items():
                if (group, key) not in known:
                    known.add((group, key))
                    if e := build(coordinator, group, key, value):
                        notify.append(e)
        if notify:
            async_add(notify)

    check()
    entry.async_on_unload(coordinator.async_add_listener(check))
