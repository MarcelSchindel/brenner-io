#pragma once
#include "esphome/core/component.h"
#include "boiler_model.h"

#include <driver/uart.h>

namespace esphome::ems_simulator {

/// For testing without a boiler: sends made-up EMS telegrams. Never connect this to the real bus.
class EmsSimulator : public Component {
 public:
  void setup() override;
  void loop() override;
  void dump_config() override;
  // Start after the reader, so its input is already configured
  float get_setup_priority() const override { return setup_priority::LATE; }

  void set_tx_pin(int pin) { this->tx_pin_ = pin; }
  void set_fault(bool fault) { this->model_.set_fault(fault); }
  void set_paused(bool paused) { this->paused_ = paused; }

 protected:
  static constexpr uart_port_t UART = UART_NUM_2;

  ems_sim::BoilerModel model_;
  std::vector<ems_sim::Frame> pending_;
  size_t next_{0};
  int tx_pin_{-1};
  bool paused_{false};
  uint32_t last_step_{0};
  uint32_t last_send_{0};
  uint32_t last_cycle_{0};
};

}  // namespace esphome::ems_simulator
