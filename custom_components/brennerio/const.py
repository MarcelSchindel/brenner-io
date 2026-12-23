"""Constants for Brenner:IO."""

from datetime import timedelta

DOMAIN = "brennerio"
VERSION = "1.0.1"
UPDATE_INTERVAL = timedelta(seconds=10)
SIGNAL = f"{DOMAIN}_update"
PANEL_PATH = "brenner-io"
STATIC_URL = "/brennerio_files"
# Keys with a name in translations/
TRANSLATED = {
    "ems_bus",
    "burner",
    "fan",
    "ignition",
    "oil_preheater",
    "boiler_pump",
    "circulation_pump",
    "hot_water_heating",
    "low_oil",
    "fault",
    "status_code",
    "status_number",
    "boiler_temperature",
    "boiler_target_temperature",
    "exhaust_temperature",
    "flame_current",
    "burner_starts",
    "burner_runtime",
    "burner_starts_heating",
    "burner_runtime_heating",
    "outdoor_temperature",
    "hot_water_temperature",
    "hot_water_target_temperature",
    "flow_target_circuit_1",
    "room_target_circuit_1",
    "receive_errors",
    "last_burner_run",
    "runtime_per_start",
    "estimated_oil_consumption",
    "tank",
    "days_left",
    "today",
    "month",
    "month_cost",
    "average",
    "price",
    "market_price",
    "fill_level",
}
