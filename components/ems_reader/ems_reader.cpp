#include "ems_reader.h"

#include "esphome/core/hal.h"
#include "esphome/core/log.h"

#include <cmath>
#include <cstdio>

namespace esphome::ems_reader {

static const char *const TAG = "ems_reader";
static constexpr uint32_t OFFLINE_AFTER_MS = 60000;
static constexpr int RX_BUFFER = 2048;
static constexpr int EVENT_QUEUE = 1024;  // worst case one event per byte, about 1 s of headroom

void EmsReader::setup() {
  uart_config_t cfg = {};
  cfg.baud_rate = 9600;
  cfg.data_bits = UART_DATA_8_BITS;
  cfg.parity = UART_PARITY_DISABLE;
  cfg.stop_bits = UART_STOP_BITS_1;
  cfg.flow_ctrl = UART_HW_FLOWCTRL_DISABLE;
  cfg.source_clk = UART_SCLK_DEFAULT;

  esp_err_t err = uart_driver_install(this->uart_num_, RX_BUFFER, 0, EVENT_QUEUE, &this->queue_, 0);
  if (err == ESP_OK)
    err = uart_param_config(this->uart_num_, &cfg);
  if (err == ESP_OK)  // TX is deliberately left unassigned
    err = uart_set_pin(this->uart_num_, UART_PIN_NO_CHANGE, this->rx_pin_, UART_PIN_NO_CHANGE, UART_PIN_NO_CHANGE);
  if (err == ESP_OK && this->inverted_)
    err = uart_set_line_inverse(this->uart_num_, UART_SIGNAL_RXD_INV);
  // Take every byte immediately, so data is always queued before the break that follows it.
  if (err == ESP_OK)
    err = uart_set_rx_full_threshold(this->uart_num_, 1);
  if (err != ESP_OK) {
    ESP_LOGE(TAG, "UART error: %s", esp_err_to_name(err));
    this->mark_failed();
    return;
  }
#ifdef USE_BINARY_SENSOR
  if (this->connected_sensor_ != nullptr)
    this->connected_sensor_->publish_initial_state(false);
#endif
}

void EmsReader::resync_() {
  uart_flush_input(this->uart_num_);
  xQueueReset(this->queue_);
  this->frame_len_ = 0;
  this->frame_overflow_ = false;
  this->synced_ = false;
}

void EmsReader::loop() {
  // A full queue means events were lost: resynchronize.
  if (uxQueueSpacesAvailable(this->queue_) == 0) {
    ESP_LOGW(TAG, "Receive queue overflow, resynchronizing");
    this->resync_();
  }

  uart_event_t event;
  while (xQueueReceive(this->queue_, &event, 0) == pdTRUE) {
    if (event.type == UART_DATA) {
      size_t left = event.size;
      while (left > 0) {
        uint8_t byte;
        if (uart_read_bytes(this->uart_num_, &byte, 1, 0) != 1)
          break;
        left--;
        if (this->frame_len_ < MAX_FRAME) {
          this->frame_[this->frame_len_++] = byte;
        } else {
          this->frame_overflow_ = true;
        }
      }
    } else if (event.type == UART_BREAK) {
      // Before the first break the telegram may be incomplete.
      if (this->synced_ && !this->frame_overflow_ && this->frame_len_ > 0) {
        this->frame_len_--;  // the break itself is read as 0x00
        this->handle_frame_();
      }
      this->synced_ = true;
      this->frame_len_ = 0;
      this->frame_overflow_ = false;
    } else if (event.type == UART_FIFO_OVF || event.type == UART_BUFFER_FULL) {
      ESP_LOGW(TAG, "UART buffer overflow, resynchronizing");
      this->resync_();
      break;
    }
  }

  if (this->connected_ && millis() - this->last_telegram_ > OFFLINE_AFTER_MS)
    this->set_connected_(false);
}

void EmsReader::handle_frame_() {
  ems::Telegram t{};
  const ems::ParseResult result = ems::parse(this->frame_, this->frame_len_, t);

  if (result == ems::ParseResult::POLL || result == ems::ParseResult::TOO_SHORT)
    return;
  if (result == ems::ParseResult::BAD_CRC) {
    this->crc_errors_++;
#ifdef USE_SENSOR
    if (this->crc_error_sensor_ != nullptr)
      this->crc_error_sensor_->publish_state(this->crc_errors_);
#endif
    ESP_LOGV(TAG, "Bad checksum (%u bytes)", (unsigned) this->frame_len_);
    return;
  }

  this->good_++;
  this->last_telegram_ = millis();
  this->set_connected_(true);

  if (this->log_telegrams_) {
    char hex[MAX_FRAME * 3 + 1];
    size_t pos = 0;
    for (size_t i = 0; i < this->frame_len_; i++)
      pos += snprintf(hex + pos, sizeof(hex) - pos, "%02X ", this->frame_[i]);
    ESP_LOGI(TAG, "RX %s", hex);
  }

  if (result == ems::ParseResult::OK)
    this->publish_(t);
}

void EmsReader::publish_(const ems::Telegram &t) {
#ifdef USE_SENSOR
  for (size_t i = 0; i < static_cast<size_t>(ems::Num::COUNT); i++) {
    sensor::Sensor *s = this->nums_[i];
    if (s == nullptr)
      continue;
    float value = NAN;
    if (ems::read_num(t, static_cast<ems::Num>(i), value) == ems::Value::ABSENT)
      continue;
    float &last = this->last_nums_[i];
    if (s->has_state() && (last == value || (std::isnan(last) && std::isnan(value))))
      continue;
    last = value;
    s->publish_state(value);
  }
#endif
#ifdef USE_BINARY_SENSOR
  for (size_t i = 0; i < static_cast<size_t>(ems::Bit::COUNT); i++) {
    bool value;
    if (this->bits_[i] != nullptr && ems::read_bit(t, static_cast<ems::Bit>(i), value))
      this->bits_[i]->publish_state(value);  // BinarySensor only forwards changes
  }
#endif
#ifdef USE_TEXT_SENSOR
  std::string text;
  if (this->status_code_ != nullptr && ems::read_status_code(t, text) &&
      (!this->status_code_->has_state() || this->status_code_->state != text))
    this->status_code_->publish_state(text);
  if (this->fault_ != nullptr && ems::read_fault(t, text) &&
      (!this->fault_->has_state() || this->fault_->state != text))
    this->fault_->publish_state(text);
#endif
}

void EmsReader::set_connected_(bool connected) {
  if (this->connected_ == connected)
    return;
  this->connected_ = connected;
  if (connected) {
    ESP_LOGI(TAG, "EMS bus connected");
  } else {
    ESP_LOGW(TAG, "No valid telegram for %u s", (unsigned) (OFFLINE_AFTER_MS / 1000));
  }
#ifdef USE_BINARY_SENSOR
  if (this->connected_sensor_ != nullptr)
    this->connected_sensor_->publish_state(connected);
#endif
  if (connected)
    return;
  // Do not leave stale values looking current
#ifdef USE_SENSOR
  for (size_t i = 0; i < static_cast<size_t>(ems::Num::COUNT); i++) {
    this->last_nums_[i] = NAN;
    if (this->nums_[i] != nullptr && this->nums_[i]->has_state())
      this->nums_[i]->publish_state(NAN);
  }
#endif
#ifdef USE_BINARY_SENSOR
  for (auto *s : this->bits_) {
    if (s != nullptr)
      s->invalidate_state();
  }
#endif
}

void EmsReader::dump_config() {
  ESP_LOGCONFIG(TAG,
                "EMS reader (read-only):\n"
                "  RX pin: GPIO%d%s\n"
                "  UART: %d",
                this->rx_pin_, this->inverted_ ? " (inverted)" : "", (int) this->uart_num_);
}

}  // namespace esphome::ems_reader
