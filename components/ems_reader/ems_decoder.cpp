#include "ems_decoder.h"

#include <cstdio>

namespace ems {

namespace {

struct NumField {
  Num id;
  uint8_t src;
  uint16_t type;
  uint8_t offset;
  uint8_t size;
  bool is_signed;
  bool zero_is_missing;
  float scale;
};

struct BitField {
  Bit id;
  uint8_t src;
  uint16_t type;
  uint8_t offset;
  uint8_t bit;
};

constexpr uint8_t B = ADDR_BOILER;
constexpr uint8_t C = ADDR_CONTROLLER;

// Order must match the enum (checked at compile time).
constexpr NumField NUM_FIELDS[] = {
    {Num::BOILER_TEMP, B, 0xE4, 7, 2, false, false, 0.1f},
    {Num::BOILER_TEMP_SET, B, 0xE4, 6, 1, false, false, 1.0f},
    {Num::BURNER_POWER, B, 0xE4, 10, 1, false, false, 1.0f},
    {Num::FLAME_CURRENT, B, 0xE4, 19, 2, false, false, 0.1f},
    {Num::RETURN_TEMP, B, 0xE4, 17, 2, false, true, 0.1f},
    {Num::PRESSURE, B, 0xE4, 21, 1, false, true, 0.1f},
    {Num::EXHAUST_TEMP, B, 0xE4, 31, 2, false, false, 0.1f},
    {Num::STATUS_NUMBER, B, 0xE4, 4, 2, false, false, 1.0f},
    {Num::BURNER_STARTS, B, 0xE5, 10, 3, false, false, 1.0f},
    {Num::BURNER_MINUTES, B, 0xE5, 13, 3, false, false, 1.0f},
    {Num::BURNER_STARTS_HEATING, B, 0xE5, 22, 3, false, false, 1.0f},
    {Num::BURNER_MINUTES_HEATING, B, 0xE5, 19, 3, false, false, 1.0f},
    {Num::PUMP_MODULATION, B, 0xE5, 25, 1, false, false, 1.0f},
    {Num::OUTDOOR_TEMP, B, 0xD1, 0, 2, true, false, 0.1f},
    {Num::DHW_TEMP, B, 0xE9, 1, 2, false, false, 0.1f},
    {Num::DHW_TEMP_SET, B, 0xE9, 0, 1, false, false, 1.0f},
    {Num::UPTIME_MINUTES, B, 0x14, 0, 3, false, false, 1.0f},
    {Num::HC1_FLOW_SET, C, 0x2A5, 4, 1, false, false, 1.0f},
    {Num::HC1_ROOM_SET, C, 0x2A5, 3, 1, false, false, 0.5f},
    {Num::HC1_ROOM_TEMP, C, 0x2A5, 0, 2, true, false, 0.1f},
    {Num::HC2_FLOW_SET, C, 0x2A6, 4, 1, false, false, 1.0f},
    {Num::HC2_ROOM_SET, C, 0x2A6, 3, 1, false, false, 0.5f},
    {Num::HC2_ROOM_TEMP, C, 0x2A6, 0, 2, true, false, 0.1f},
};
static_assert(sizeof(NUM_FIELDS) / sizeof(NUM_FIELDS[0]) == static_cast<size_t>(Num::COUNT), "NUM_FIELDS incomplete");

constexpr BitField BIT_FIELDS[] = {
    {Bit::BURNER, B, 0xE4, 11, 0},
    {Bit::FAN, B, 0xE5, 2, 2},
    {Bit::IGNITION, B, 0xE5, 2, 3},
    {Bit::OIL_PREHEATER, B, 0xE5, 2, 4},
    {Bit::BOILER_PUMP, B, 0xE5, 2, 5},
    {Bit::CIRCULATION_PUMP, B, 0xE5, 2, 7},
    {Bit::DHW_ACTIVE, B, 0xE9, 12, 4},
};
static_assert(sizeof(BIT_FIELDS) / sizeof(BIT_FIELDS[0]) == static_cast<size_t>(Bit::COUNT), "BIT_FIELDS incomplete");

constexpr bool nums_ordered() {
  for (size_t i = 0; i < static_cast<size_t>(Num::COUNT); i++)
    if (NUM_FIELDS[i].id != static_cast<Num>(i))
      return false;
  return true;
}
constexpr bool bits_ordered() {
  for (size_t i = 0; i < static_cast<size_t>(Bit::COUNT); i++)
    if (BIT_FIELDS[i].id != static_cast<Bit>(i))
      return false;
  return true;
}
static_assert(nums_ordered() && bits_ordered(), "tables and enums do not match");

// Large records arrive in chunks with an offset; only read fields that are fully contained.
const uint8_t *field_ptr(const Telegram &t, uint8_t src, uint16_t type, uint8_t offset, uint8_t size) {
  if (t.src != src || t.type != type || offset < t.offset || offset + size > t.offset + t.len)
    return nullptr;
  return t.data + (offset - t.offset);
}

bool printable(uint8_t c) { return c > 0x20 && c < 0x7F; }

void append_code(std::string &s, const uint8_t *p, size_t n) {
  for (size_t i = 0; i < n; i++)
    if (printable(p[i]))
      s += static_cast<char>(p[i]);
}

}  // namespace

uint8_t crc(const uint8_t *data, size_t len) {
  uint8_t c = 0;
  for (size_t i = 0; i < len; i++) {
    c = static_cast<uint8_t>((c << 1) ^ ((c & 0x80) ? 0x19 : 0x00));
    c ^= data[i];
  }
  return c;
}

ParseResult parse(const uint8_t *raw, size_t len, Telegram &out) {
  if (len <= 1)
    return ParseResult::POLL;
  // source, destination, type, offset, at least one data byte, checksum
  if (len < 6)
    return ParseResult::TOO_SHORT;
  if (crc(raw, len - 1) != raw[len - 1] || (raw[0] & 0x7F) == 0)
    return ParseResult::BAD_CRC;

  out.src = raw[0] & 0x7F;
  out.dest = raw[1] & 0x7F;
  out.offset = raw[3];
  if (raw[1] & 0x80)
    return ParseResult::READ_REQUEST;

  if (raw[2] == 0xFF) {
    if (len < 8)
      return ParseResult::TOO_SHORT;
    out.type = static_cast<uint16_t>(((raw[4] << 8) | raw[5]) + 0x100);
    out.data = raw + 6;
    out.len = static_cast<uint8_t>(len - 7);
  } else {
    out.type = raw[2];
    out.data = raw + 4;
    out.len = static_cast<uint8_t>(len - 5);
  }
  return ParseResult::OK;
}

Value read_num(const Telegram &t, Num id, float &out) {
  const NumField &f = NUM_FIELDS[static_cast<size_t>(id)];
  const uint8_t *p = field_ptr(t, f.src, f.type, f.offset, f.size);
  if (p == nullptr)
    return Value::ABSENT;

  uint32_t raw = 0;
  for (uint8_t i = 0; i < f.size; i++)
    raw = (raw << 8) | p[i];

  // Placeholders the controller uses for "no sensor / no value"
  const bool missing = (f.size == 1 && raw == 0xFF) || (f.size == 3 && raw == 0xFFFFFF) ||
                       (f.size == 2 && (raw == 0x8000 || raw == 0x8300 || raw == 0x7D00 ||
                                        (raw == 0xFFFF && !f.is_signed))) ||
                       (f.zero_is_missing && raw == 0);
  if (missing)
    return Value::NO_SENSOR;

  const int32_t value = (f.is_signed && f.size == 2) ? static_cast<int16_t>(raw) : static_cast<int32_t>(raw);
  out = static_cast<float>(value) * f.scale;
  return Value::VALID;
}

bool read_bit(const Telegram &t, Bit id, bool &out) {
  const BitField &f = BIT_FIELDS[static_cast<size_t>(id)];
  const uint8_t *p = field_ptr(t, f.src, f.type, f.offset, 1);
  if (p == nullptr)
    return false;
  out = (*p >> f.bit) & 1;
  return true;
}

bool read_status_code(const Telegram &t, std::string &out) {
  const uint8_t *p = field_ptr(t, ADDR_BOILER, 0xE4, 1, 3);
  if (p == nullptr)
    return false;
  out.clear();
  append_code(out, p, 3);
  return true;
}

bool read_fault(const Telegram &t, std::string &out) {
  const uint8_t *p = field_ptr(t, ADDR_BOILER, 0xBF, 3, 7);
  if (p == nullptr)
    return false;
  out.clear();
  if (p[0] == 0) {
    out = "none";
    return true;
  }
  append_code(out, p + 2, 3);
  char tail[32];
  snprintf(tail, sizeof(tail), "%s%u (class %u)", out.empty() ? "" : " ", static_cast<unsigned>((p[5] << 8) | p[6]),
           static_cast<unsigned>(p[0]));
  out += tail;
  return true;
}

}  // namespace ems
