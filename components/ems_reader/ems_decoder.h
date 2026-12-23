#pragma once
// Platform-independent EMS decoder (no ESPHome dependency, so it can be tested on a PC).
#include <cstddef>
#include <cstdint>
#include <string>

namespace ems {

constexpr uint8_t ADDR_BOILER = 0x08;      // MC110
constexpr uint8_t ADDR_CONTROLLER = 0x10;  // RC300 / RC310

struct Telegram {
  uint8_t src;
  uint8_t dest;
  uint16_t type;  // EMS: type byte, EMS plus: 0x100 + type
  uint8_t offset;
  const uint8_t *data;
  uint8_t len;
};

uint8_t crc(const uint8_t *data, size_t len);

enum class ParseResult : uint8_t { OK, POLL, READ_REQUEST, BAD_CRC, TOO_SHORT };

/// Splits the raw bytes of a telegram (including checksum, without break).
ParseResult parse(const uint8_t *raw, size_t len, Telegram &out);

enum class Num : uint8_t {
  BOILER_TEMP,
  BOILER_TEMP_SET,
  BURNER_POWER,
  FLAME_CURRENT,
  RETURN_TEMP,
  PRESSURE,
  EXHAUST_TEMP,
  STATUS_NUMBER,
  BURNER_STARTS,
  BURNER_MINUTES,
  BURNER_STARTS_HEATING,
  BURNER_MINUTES_HEATING,
  PUMP_MODULATION,
  OUTDOOR_TEMP,
  DHW_TEMP,
  DHW_TEMP_SET,
  UPTIME_MINUTES,
  HC1_FLOW_SET,
  HC1_ROOM_SET,
  HC1_ROOM_TEMP,
  HC2_FLOW_SET,
  HC2_ROOM_SET,
  HC2_ROOM_TEMP,
  COUNT
};

enum class Bit : uint8_t {
  BURNER,
  FAN,
  IGNITION,
  OIL_PREHEATER,
  BOILER_PUMP,
  CIRCULATION_PUMP,
  DHW_ACTIVE,
  COUNT
};

enum class Value : uint8_t { ABSENT, NO_SENSOR, VALID };

/// ABSENT: field not in this telegram. NO_SENSOR: controller reports "no sensor".
Value read_num(const Telegram &t, Num id, float &out);
bool read_bit(const Telegram &t, Bit id, bool &out);

/// Status code from 0xE4, e.g. "0H".
bool read_status_code(const Telegram &t, std::string &out);
/// Fault from 0xBF: "none" or "6A 577 (class 10)".
bool read_fault(const Telegram &t, std::string &out);

}  // namespace ems
