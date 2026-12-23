#include "boiler_model.h"

namespace ems_sim {

namespace {

constexpr float FLOW_SET = 55.0f;
constexpr float ON_BELOW = 50.0f;
constexpr float OFF_ABOVE = 62.0f;

uint8_t crc(const Frame &f) {
  uint8_t c = 0;
  for (uint8_t b : f) {
    c = static_cast<uint8_t>((c << 1) ^ ((c & 0x80) ? 0x19 : 0x00));
    c ^= b;
  }
  return c;
}

void put16(Frame &d, size_t pos, int value) {
  d[pos] = static_cast<uint8_t>(value >> 8);
  d[pos + 1] = static_cast<uint8_t>(value);
}

void put24(Frame &d, size_t pos, uint32_t value) {
  d[pos] = static_cast<uint8_t>(value >> 16);
  d[pos + 1] = static_cast<uint8_t>(value >> 8);
  d[pos + 2] = static_cast<uint8_t>(value);
}

Frame build(Frame header, const Frame &data) {
  header.insert(header.end(), data.begin(), data.end());
  header.push_back(crc(header));
  return header;
}

int tenths(float v) { return static_cast<int>(v * 10.0f + (v < 0 ? -0.5f : 0.5f)); }

}  // namespace

void BoilerModel::step() {
  this->phase_seconds_++;
  const Phase before = this->phase_;

  if (this->fault_) {
    this->phase_ = Phase::OFF;
  } else {
    switch (this->phase_) {
      case Phase::OFF:
        if (this->boiler_ < ON_BELOW)
          this->phase_ = Phase::PREHEAT;
        break;
      case Phase::PREHEAT:
        if (this->phase_seconds_ >= 15)
          this->phase_ = Phase::IGNITION;
        break;
      case Phase::IGNITION:
        if (this->phase_seconds_ >= 6) {
          this->phase_ = Phase::BURNING;
          this->starts_++;
        }
        break;
      case Phase::BURNING:
        this->burner_seconds_++;
        if (this->boiler_ > OFF_ABOVE)
          this->phase_ = Phase::OFF;
        break;
    }
  }
  if (this->phase_ != before)
    this->phase_seconds_ = 0;

  // Time lapse: one burner cycle takes a few minutes
  if (this->burner()) {
    this->boiler_ += 0.12f;
    this->exhaust_ += (72.0f - this->exhaust_) * 0.05f;
  } else {
    if (this->boiler_ > 25.0f)
      this->boiler_ -= 0.08f;
    this->exhaust_ += (35.0f - this->exhaust_) * 0.01f;
  }
}

std::vector<Frame> BoilerModel::frames() const {
  const bool burning = this->burner();
  std::vector<Frame> out;

  Frame e4(27, 0);
  e4[1] = 0x20;
  e4[2] = burning ? '-' : '0';
  e4[3] = burning ? 'H' : 'Y';
  put16(e4, 4, burning ? 200 : 204);
  e4[6] = static_cast<uint8_t>(FLOW_SET);
  put16(e4, 7, tenths(this->boiler_));
  e4[9] = 100;
  e4[10] = burning ? 100 : 0;
  e4[11] = burning ? 0x03 : 0x02;
  put16(e4, 19, burning ? 520 : 0);
  put16(e4, 23, tenths(this->boiler_));
  out.push_back(build({0x08, 0x00, 0xE4, 0x00}, e4));

  Frame e4b(8, 0);  // continued at offset 27, exhaust temperature at 31
  put16(e4b, 0, 185);
  put16(e4b, 4, tenths(this->exhaust_));
  out.push_back(build({0x08, 0x00, 0xE4, 0x1B}, e4b));

  Frame e5(27, 0);
  uint8_t relays = 0x20;  // boiler pump
  if (this->phase_ == Phase::PREHEAT)
    relays |= 0x10;
  if (this->phase_ == Phase::IGNITION)
    relays |= 0x04 | 0x08;
  if (burning)
    relays |= 0x01 | 0x04;
  e5[2] = relays;
  put24(e5, 10, this->starts_);
  put24(e5, 13, this->minutes());
  put24(e5, 19, this->minutes() * 8 / 10);
  put24(e5, 22, this->starts_ * 7 / 10);
  e5[25] = 100;
  out.push_back(build({0x08, 0x00, 0xE5, 0x00}, e5));

  Frame e9(26, 0);
  e9[0] = 50;
  put16(e9, 1, 478);
  put16(e9, 3, 478);
  out.push_back(build({0x08, 0x00, 0xE9, 0x00}, e9));

  Frame d1(2, 0);
  put16(d1, 0, -35);  // -3.5 °C, exercises negative values
  out.push_back(build({0x08, 0x00, 0xD1, 0x00}, d1));

  Frame bf(24, 0);
  bf[0] = 0x08;
  bf[1] = 0x85;
  if (this->fault_) {
    bf[3] = 0x0A;
    bf[4] = 0x11;
    bf[5] = 0x0A;
    bf[6] = '6';
    bf[7] = 'A';
    put16(bf, 8, 577);
  }
  out.push_back(build({0x08, 0x00, 0xBF, 0x00}, bf));

  Frame hc1(25, 0);
  put16(hc1, 0, 0x8000);  // no room sensor
  hc1[3] = 42;            // 21.0 °C
  hc1[4] = static_cast<uint8_t>(FLOW_SET);
  out.push_back(build({0x10, 0x00, 0xFF, 0x00, 0x01, 0xA5}, hc1));

  return out;
}

}  // namespace ems_sim
