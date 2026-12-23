"""For testing only: generates EMS telegrams of a made-up boiler."""

import esphome.codegen as cg
import esphome.config_validation as cv
from esphome import pins
from esphome.components.esp32 import include_builtin_idf_component
from esphome.const import CONF_ID, CONF_TX_PIN

CODEOWNERS = ["@MarcelSchindel"]

simulator_ns = cg.esphome_ns.namespace("ems_simulator")
EmsSimulator = simulator_ns.class_("EmsSimulator", cg.Component)

CONFIG_SCHEMA = cv.All(
    cv.Schema(
        {
            cv.GenerateID(): cv.declare_id(EmsSimulator),
            cv.Required(CONF_TX_PIN): pins.internal_gpio_output_pin_number,
        }
    ).extend(cv.COMPONENT_SCHEMA),
    cv.only_on_esp32,
)


async def to_code(config):
    include_builtin_idf_component("esp_driver_uart")
    include_builtin_idf_component("esp_driver_gpio")
    var = cg.new_Pvariable(config[CONF_ID])
    await cg.register_component(var, config)
    cg.add(var.set_tx_pin(config[CONF_TX_PIN]))
