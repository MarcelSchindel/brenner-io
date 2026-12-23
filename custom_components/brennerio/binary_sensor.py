"""Burner, pumps and warnings."""

from __future__ import annotations

from typing import Any

from homeassistant.components.binary_sensor import BinarySensorDeviceClass, BinarySensorEntity
from homeassistant.const import EntityCategory
from homeassistant.core import HomeAssistant
from homeassistant.helpers.entity_platform import AddConfigEntryEntitiesCallback

from .coordinator import BrennerConfigEntry, BrennerCoordinator
from .entity import BrennerEntity, add_when_available

ICONS = {
    "burner": "mdi:fire",
    "fan": "mdi:fan",
    "ignition": "mdi:flash",
    "oil_preheater": "mdi:heating-coil",
    "boiler_pump": "mdi:pump",
    "circulation_pump": "mdi:pump",
    "hot_water_heating": "mdi:water-boiler",
}


async def async_setup_entry(
    hass: HomeAssistant, entry: BrennerConfigEntry, async_add_entities: AddConfigEntryEntitiesCallback
) -> None:
    """Set up binary sensors."""

    def build(k: BrennerCoordinator, group: str, key: str, value: dict[str, Any]) -> BinarySensorEntity | None:
        if key == "fault":
            return BrennerFaultSensor(k, group, key)
        if key == "low_oil" or value.get("kind") == "binary":
            return BrennerBinarySensor(k, group, key)
        return None

    add_when_available(entry, async_add_entities, build)


class BrennerBinarySensor(BrennerEntity, BinarySensorEntity):
    """On or off."""

    def __init__(self, k: BrennerCoordinator, group: str, key: str) -> None:
        super().__init__(k, group, key)
        self._attr_icon = ICONS.get(key)
        if key == "ems_bus":
            self._attr_device_class = BinarySensorDeviceClass.CONNECTIVITY
            self._attr_entity_category = EntityCategory.DIAGNOSTIC
        elif key == "low_oil":
            self._attr_device_class = BinarySensorDeviceClass.PROBLEM

    @property
    def is_on(self) -> bool | None:
        """Current state."""
        return self.value.get("value")


class BrennerFaultSensor(BrennerEntity, BinarySensorEntity):
    """Tells whether the boiler reports a fault. The text is in the fault sensor."""

    _attr_device_class = BinarySensorDeviceClass.PROBLEM

    def __init__(self, k: BrennerCoordinator, group: str, key: str) -> None:
        super().__init__(k, group, key)
        self._attr_unique_id = f"{k.identifier}_fault_active"
        self._attr_translation_key = "fault_active"

    @property
    def is_on(self) -> bool | None:
        """Is there a fault?"""
        text = self.value.get("value")
        return None if text is None else text != "" and text.lower() != "none"
