#include "ems_simulator.h"

#include "esphome/core/hal.h"
#include "esphome/core/log.h"

#include <driver/gpio.h>

namespace esphome::ems_simulator {

static const char *const TAG = "ems_simulator";
static constexpr uint32_t CYCLE_MS = 3000;
static constexpr uint32_t GAP_MS = 60;  // the longest telegram takes about 36 ms at 9600 baud
static constexpr int BREAK_BITS = 12;   // longer than one character (10 bits)

void EmsSimulator::setup() {
  uart_config_t cfg = {};
  cfg.baud_rate = 9600;
  cfg.data_bits = UART_DATA_8_BITS;
  cfg.parity = UART_PARITY_DISABLE;
  cfg.stop_bits = UART_STOP_BITS_1;
  cfg.flow_ctrl = UART_HW_FLOWCTRL_DISABLE;
  cfg.source_clk = UART_SCLK_DEFAULT;

  esp_err_t err = uart_driver_install(UART, 256, 1024, 0, nullptr, 0);
  if (err == ESP_OK)
    err = uart_param_config(UART, &cfg);
  if (err == ESP_OK)
    err = uart_set_pin(UART, this->tx_pin_, UART_PIN_NO_CHANGE, UART_PIN_NO_CHANGE, UART_PIN_NO_CHANGE);
  // The reader may listen on the same pin, so no jumper wire is needed.
  if (err == ESP_OK)
    err = gpio_input_enable(static_cast<gpio_num_t>(this->tx_pin_));
  if (err != ESP_OK) {
    ESP_LOGE(TAG, "UART error: %s", esp_err_to_name(err));
    this->mark_failed();
  }
}

void EmsSimulator::loop() {
  const uint32_t now = millis();

  if (now - this->last_step_ >= 1000) {
    this->last_step_ += 1000;
    this->model_.step();
  }

  if (this->paused_) {
    this->pending_.clear();
    this->next_ = 0;
    return;
  }

  if (this->next_ >= this->pending_.size()) {
    if (now - this->last_cycle_ < CYCLE_MS)
      return;
    this->last_cycle_ = now;
    this->pending_ = this->model_.frames();
    this->next_ = 0;
  }

  if (now - this->last_send_ < GAP_MS)
    return;
  this->last_send_ = now;
  const ems_sim::Frame &frame = this->pending_[this->next_++];
  uart_write_bytes_with_break(UART, frame.data(), frame.size(), BREAK_BITS);
}

void EmsSimulator::dump_config() {
  ESP_LOGCONFIG(TAG, "EMS simulator (test data!):\n  TX pin: GPIO%d", this->tx_pin_);
}

}  // namespace esphome::ems_simulator
