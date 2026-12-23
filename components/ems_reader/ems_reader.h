#pragma once
#include "esphome/core/component.h"
#include "esphome/core/defines.h"
#ifdef USE_SENSOR
#include "esphome/components/sensor/sensor.h"
#endif
#ifdef USE_BINARY_SENSOR
#include "esphome/components/binary_sensor/binary_sensor.h"
#endif
#ifdef USE_TEXT_SENSOR
#include "esphome/components/text_sensor/text_sensor.h"
#endif
#include "ems_decoder.h"

#include <driver/uart.h>
#include <freertos/FreeRTOS.h>
#include <freertos/queue.h>

namespace esphome::ems_reader {

/// Reads the EMS bus. A transmit pin is never configured, so the boiler cannot be affected.
class EmsReader : public Component {
 public:
  void setup() override;
  void loop() override;
  void dump_config() override;
  float get_setup_priority() const override { return setup_priority::DATA; }

  void set_rx_pin(int pin) { this->rx_pin_ = pin; }
  void set_uart_num(int num) { this->uart_num_ = static_cast<uart_port_t>(num); }
  void set_inverted(bool inverted) { this->inverted_ = inverted; }
  void set_log_telegrams(bool log) { this->log_telegrams_ = log; }

#ifdef USE_SENSOR
  void set_num_sensor(ems::Num id, sensor::Sensor *s) { this->nums_[static_cast<size_t>(id)] = s; }
  void set_crc_error_sensor(sensor::Sensor *s) { this->crc_error_sensor_ = s; }
#endif
#ifdef USE_BINARY_SENSOR
  void set_bit_sensor(ems::Bit id, binary_sensor::BinarySensor *s) { this->bits_[static_cast<size_t>(id)] = s; }
  void set_connected_sensor(binary_sensor::BinarySensor *s) { this->connected_sensor_ = s; }
#endif
#ifdef USE_TEXT_SENSOR
  void set_status_code_sensor(text_sensor::TextSensor *s) { this->status_code_ = s; }
  void set_fault_sensor(text_sensor::TextSensor *s) { this->fault_ = s; }
#endif

 protected:
  void handle_frame_();
  void publish_(const ems::Telegram &t);
  void set_connected_(bool connected);
  void resync_();

  static constexpr size_t MAX_FRAME = 64;

  QueueHandle_t queue_{nullptr};
  uart_port_t uart_num_{UART_NUM_1};
  int rx_pin_{-1};
  bool inverted_{false};
  bool log_telegrams_{false};

  uint8_t frame_[MAX_FRAME];
  size_t frame_len_{0};
  bool frame_overflow_{false};
  bool synced_{false};

  uint32_t last_telegram_{0};
  bool connected_{false};
  uint32_t good_{0};
  uint32_t crc_errors_{0};

#ifdef USE_SENSOR
  sensor::Sensor *nums_[static_cast<size_t>(ems::Num::COUNT)]{};
  float last_nums_[static_cast<size_t>(ems::Num::COUNT)]{};
  sensor::Sensor *crc_error_sensor_{nullptr};
#endif
#ifdef USE_BINARY_SENSOR
  binary_sensor::BinarySensor *bits_[static_cast<size_t>(ems::Bit::COUNT)]{};
  binary_sensor::BinarySensor *connected_sensor_{nullptr};
#endif
#ifdef USE_TEXT_SENSOR
  text_sensor::TextSensor *status_code_{nullptr};
  text_sensor::TextSensor *fault_{nullptr};
#endif
};

}  // namespace esphome::ems_reader
