"""Passively reads the EMS bus of a Buderus boiler (GB125 / MC110 / RC300)."""

import esphome.codegen as cg
import esphome.config_validation as cv
from esphome import pins
from esphome.components.esp32 import include_builtin_idf_component
from esphome.const import CONF_ID, CONF_INVERTED, CONF_RX_PIN

CODEOWNERS = ["@MarcelSchindel"]

CONF_EMS_ID = "ems_id"
CONF_UART_NUM = "uart_num"
CONF_LOG_TELEGRAMS = "log_telegrams"

ems_ns = cg.global_ns.namespace("ems")
Num = ems_ns.enum("Num", is_class=True)
Bit = ems_ns.enum("Bit", is_class=True)
reader_ns = cg.esphome_ns.namespace("ems_reader")
EmsReader = reader_ns.class_("EmsReader", cg.Component)

CONFIG_SCHEMA = cv.All(
    cv.Schema(
        {
            cv.GenerateID(): cv.declare_id(EmsReader),
            cv.Required(CONF_RX_PIN): pins.internal_gpio_input_pin_number,
            cv.Optional(CONF_INVERTED, default=False): cv.boolean,
            # UART0 belongs to the logger
            cv.Optional(CONF_UART_NUM, default=1): cv.int_range(min=1, max=2),
            cv.Optional(CONF_LOG_TELEGRAMS, default=False): cv.boolean,
        }
    ).extend(cv.COMPONENT_SCHEMA),
    cv.only_on_esp32,
)

CHILD_SCHEMA = cv.Schema({cv.GenerateID(CONF_EMS_ID): cv.use_id(EmsReader)})


async def to_code(config):
    include_builtin_idf_component("esp_driver_uart")
    var = cg.new_Pvariable(config[CONF_ID])
    await cg.register_component(var, config)
    cg.add(var.set_rx_pin(config[CONF_RX_PIN]))
    cg.add(var.set_inverted(config[CONF_INVERTED]))
    cg.add(var.set_uart_num(config[CONF_UART_NUM]))
    cg.add(var.set_log_telegrams(config[CONF_LOG_TELEGRAMS]))
