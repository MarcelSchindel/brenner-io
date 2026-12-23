import esphome.codegen as cg
import esphome.config_validation as cv
from esphome.components import text_sensor

from . import CHILD_SCHEMA, CONF_EMS_ID

DEPENDENCIES = ["ems_reader"]

CONF_STATUS_CODE = "status_code"
CONF_FAULT = "fault"

CONFIG_SCHEMA = CHILD_SCHEMA.extend(
    {
        cv.Optional(CONF_STATUS_CODE): text_sensor.text_sensor_schema(
            icon="mdi:information-outline"
        ),
        cv.Optional(CONF_FAULT): text_sensor.text_sensor_schema(
            icon="mdi:alert-outline"
        ),
    }
)


async def to_code(config):
    parent = await cg.get_variable(config[CONF_EMS_ID])
    if conf := config.get(CONF_STATUS_CODE):
        cg.add(parent.set_status_code_sensor(await text_sensor.new_text_sensor(conf)))
    if conf := config.get(CONF_FAULT):
        cg.add(parent.set_fault_sensor(await text_sensor.new_text_sensor(conf)))
