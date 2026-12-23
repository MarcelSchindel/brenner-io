import esphome.codegen as cg
import esphome.config_validation as cv
from esphome.components import sensor
from esphome.const import (
    DEVICE_CLASS_DURATION,
    DEVICE_CLASS_PRESSURE,
    DEVICE_CLASS_TEMPERATURE,
    ENTITY_CATEGORY_DIAGNOSTIC,
    STATE_CLASS_MEASUREMENT,
    STATE_CLASS_TOTAL_INCREASING,
    UNIT_CELSIUS,
    UNIT_MINUTE,
    UNIT_PERCENT,
)

from . import CHILD_SCHEMA, CONF_EMS_ID, Num

DEPENDENCIES = ["ems_reader"]

CONF_CRC_ERRORS = "crc_errors"


def _temp(decimals=1):
    return sensor.sensor_schema(
        unit_of_measurement=UNIT_CELSIUS,
        device_class=DEVICE_CLASS_TEMPERATURE,
        state_class=STATE_CLASS_MEASUREMENT,
        accuracy_decimals=decimals,
    )


def _percent(icon):
    return sensor.sensor_schema(
        unit_of_measurement=UNIT_PERCENT,
        icon=icon,
        state_class=STATE_CLASS_MEASUREMENT,
        accuracy_decimals=0,
    )


def _counter():
    return sensor.sensor_schema(
        icon="mdi:counter",
        state_class=STATE_CLASS_TOTAL_INCREASING,
        accuracy_decimals=0,
    )


def _minutes():
    return sensor.sensor_schema(
        unit_of_measurement=UNIT_MINUTE,
        device_class=DEVICE_CLASS_DURATION,
        state_class=STATE_CLASS_TOTAL_INCREASING,
        accuracy_decimals=0,
    )


# YAML key -> schema; the C++ name is the upper-case version of it
SENSORS = {
    "boiler_temp": _temp(),
    "boiler_temp_set": _temp(0),
    "burner_power": _percent("mdi:fire"),
    "flame_current": sensor.sensor_schema(
        unit_of_measurement="µA",
        icon="mdi:fire-alert",
        state_class=STATE_CLASS_MEASUREMENT,
        accuracy_decimals=1,
    ),
    "return_temp": _temp(),
    "pressure": sensor.sensor_schema(
        unit_of_measurement="bar",
        device_class=DEVICE_CLASS_PRESSURE,
        state_class=STATE_CLASS_MEASUREMENT,
        accuracy_decimals=1,
    ),
    "exhaust_temp": _temp(),
    "status_number": sensor.sensor_schema(
        icon="mdi:information-outline", accuracy_decimals=0
    ),
    "burner_starts": _counter(),
    "burner_minutes": _minutes(),
    "burner_starts_heating": _counter(),
    "burner_minutes_heating": _minutes(),
    "pump_modulation": _percent("mdi:pump"),
    "outdoor_temp": _temp(),
    "dhw_temp": _temp(),
    "dhw_temp_set": _temp(0),
    "uptime_minutes": _minutes(),
    "hc1_flow_set": _temp(0),
    "hc1_room_set": _temp(),
    "hc1_room_temp": _temp(),
    "hc2_flow_set": _temp(0),
    "hc2_room_set": _temp(),
    "hc2_room_temp": _temp(),
}

CONFIG_SCHEMA = CHILD_SCHEMA.extend(
    {cv.Optional(key): schema for key, schema in SENSORS.items()}
).extend(
    {
        cv.Optional(CONF_CRC_ERRORS): sensor.sensor_schema(
            icon="mdi:alert-circle-outline",
            state_class=STATE_CLASS_TOTAL_INCREASING,
            entity_category=ENTITY_CATEGORY_DIAGNOSTIC,
            accuracy_decimals=0,
        )
    }
)


async def to_code(config):
    parent = await cg.get_variable(config[CONF_EMS_ID])
    for key in SENSORS:
        if conf := config.get(key):
            sens = await sensor.new_sensor(conf)
            cg.add(parent.set_num_sensor(getattr(Num, key.upper()), sens))
    if conf := config.get(CONF_CRC_ERRORS):
        cg.add(parent.set_crc_error_sensor(await sensor.new_sensor(conf)))
