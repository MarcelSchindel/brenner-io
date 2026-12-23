#pragma once
// Simple boiler model that produces telegrams like GB125/MC110/RC300. No ESPHome dependency.
#include <cstdint>
#include <vector>

namespace ems_sim {

using Frame = std::vector<uint8_t>;

class BoilerModel {
 public:
  /// Advances the model by one second.
  void step();
  /// All telegrams of one transmit cycle, including checksum, without break.
  std::vector<Frame> frames() const;

  void set_fault(bool fault) { this->fault_ = fault; }

  bool burner() const { return this->phase_ == Phase::BURNING; }
  float boiler_temp() const { return this->boiler_; }
  uint32_t starts() const { return this->starts_; }
  uint32_t minutes() const { return this->burner_seconds_ / 60; }

 protected:
  enum class Phase : uint8_t { OFF, PREHEAT, IGNITION, BURNING };

  Phase phase_{Phase::OFF};
  uint32_t phase_seconds_{0};
  float boiler_{52.0f};
  float exhaust_{40.0f};
  uint32_t starts_{12345};
  uint32_t burner_seconds_{150000u * 60u};
  bool fault_{false};
};

}  // namespace ems_sim
