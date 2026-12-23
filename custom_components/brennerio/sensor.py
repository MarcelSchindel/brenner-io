"""Numbers and texts."""

from __future__ import annotations

from typing import Any

from homeassistant.components.sensor import SensorDeviceClass, SensorEntity, SensorStateClass
from homeassistant.const import EntityCategory, UnitOfTemperature, UnitOfTime, UnitOfVolume
from homeassistant.core import HomeAssistant
from homeassistant.helpers.entity_platform import AddConfigEntryEntitiesCallback

from .coordinator import BrennerConfigEntry, BrennerCoordinator
from .entity import BrennerEntity, add_when_available

COUNTERS = {
    "burner_starts",
    "burner_starts_heating",
    "burner_runtime",
    "burner_runtime_heating",
    "estimated_oil_consumption",
    "receive_errors",
}
DIAGNOSTIC = {"receive_errors", "status_number", "status_code"}
DEVICE_CLASSES = {
    UnitOfTemperature.CELSIUS: SensorDeviceClass.TEMPERATURE,
    UnitOfTime.MINUTES: SensorDeviceClass.DURATION,
    UnitOfVolume.LITERS: SensorDeviceClass.VOLUME,
}
ICONS = {
    "burner_starts": "mdi:counter",
    "flame_current": "mdi:fire",
    "fault": "mdi:alert-circle-outline",
    "status_code": "mdi:information-outline",
    "status_number": "mdi:numeric",
    "receive_errors": "mdi:lan-disconnect",
}


async def async_setup_entry(
    hass: HomeAssistant, entry: BrennerConfigEntry, async_add_entities: AddConfigEntryEntitiesCallback
) -> None:
    """Set up sensors."""

    def build(k: BrennerCoordinator, group: str, key: str, value: dict[str, Any]) -> BrennerSensor | None:
        if key == "low_oil" or value.get("kind") == "binary":
            return None
        return BrennerSensor(k, group, key, value)

    add_when_available(entry, async_add_entities, build)


class BrennerSensor(BrennerEntity, SensorEntity):
    """A reading or text."""

    def __init__(self, k: BrennerCoordinator, group: str, key: str, value: dict[str, Any]) -> None:
        super().__init__(k, group, key)
        unit = value.get("unit") or None
        if group == "oil":
            self._attr_device_class = SensorDeviceClass(value["class"]) if value["class"] else None
            self._attr_state_class = SensorStateClass(value["kind"]) if value["kind"] else None
            self._attr_icon = value["icon"] or None
        else:
            self._attr_icon = ICONS.get(key)
            if key in DIAGNOSTIC:
                self._attr_entity_category = EntityCategory.DIAGNOSTIC
            if value["kind"] == "number":
                self._attr_device_class = DEVICE_CLASSES.get(unit)
                if key in COUNTERS:
                    self._attr_state_class = SensorStateClass.TOTAL_INCREASING
                elif key != "status_number":
                    self._attr_state_class = SensorStateClass.MEASUREMENT
        self._attr_native_unit_of_measurement = unit
        if group == "oil" or value["kind"] == "number":
            self._attr_suggested_display_precision = value.get("decimals", 0)
        if k.made_up:
            # Made-up values do not belong in the long-term statistics
            self._attr_state_class = None

    @property
    def native_value(self) -> Any:
        """Current value."""
        return self.value.get("value")
