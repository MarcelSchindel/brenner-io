import esphome.codegen as cg
import esphome.config_validation as cv
from esphome.components import binary_sensor
from esphome.const import (
    DEVICE_CLASS_CONNECTIVITY,
    DEVICE_CLASS_RUNNING,
    ENTITY_CATEGORY_DIAGNOSTIC,
)

from . import CHILD_SCHEMA, CONF_EMS_ID, Bit

DEPENDENCIES = ["ems_reader"]

CONF_CONNECTED = "connected"

BITS = [
    "burner",
    "fan",
    "ignition",
    "oil_preheater",
    "boiler_pump",
    "circulation_pump",
    "dhw_active",
]

CONFIG_SCHEMA = CHILD_SCHEMA.extend(
    {
        cv.Optional(key): binary_sensor.binary_sensor_schema(
            device_class=DEVICE_CLASS_RUNNING
        )
        for key in BITS
    }
).extend(
    {
        cv.Optional(CONF_CONNECTED): binary_sensor.binary_sensor_schema(
            device_class=DEVICE_CLASS_CONNECTIVITY,
            entity_category=ENTITY_CATEGORY_DIAGNOSTIC,
        )
    }
)


async def to_code(config):
    parent = await cg.get_variable(config[CONF_EMS_ID])
    for key in BITS:
        if conf := config.get(key):
            sens = await binary_sensor.new_binary_sensor(conf)
            cg.add(parent.set_bit_sensor(getattr(Bit, key.upper()), sens))
    if conf := config.get(CONF_CONNECTED):
        cg.add(
            parent.set_connected_sensor(await binary_sensor.new_binary_sensor(conf))
        )
