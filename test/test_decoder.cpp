// See README.md for how to run this
#include "ems_decoder.h"
#include "boiler_model.h"

#include <cmath>
#include <cstdio>
#include <cstdlib>
#include <vector>

using namespace ems;
using Bytes = std::vector<uint8_t>;

static int failed = 0;
#define CHECK(x) \
  do { \
    if (!(x)) { \
      printf("FAILED line %d: %s\n", __LINE__, #x); \
      failed++; \
    } \
  } while (0)

static Bytes with_crc(Bytes b) {
  b.push_back(crc(b.data(), b.size()));
  return b;
}
static bool num(const Bytes &raw, Num id, float want) {
  Telegram t{};
  float v = NAN;
  return parse(raw.data(), raw.size(), t) == ParseResult::OK && read_num(t, id, v) == Value::VALID &&
         std::fabs(v - want) < 0.01f;
}
static Value state(const Bytes &raw, Num id) {
  Telegram t{};
  float v;
  parse(raw.data(), raw.size(), t);
  return read_num(t, id, v);
}
static bool bit(const Bytes &raw, Bit id) {
  Telegram t{};
  bool v = false;
  parse(raw.data(), raw.size(), t);
  return read_bit(t, id, v) && v;
}

int main() {
  Telegram t{};
  std::string s;

  // --- Real telegrams with their original checksum ---
  // RC310 asks MC110 (GB125) for its uptime
  Bytes req{0x10, 0x88, 0x14, 0x00, 0x03, 0x6E};
  CHECK(parse(req.data(), req.size(), t) == ParseResult::READ_REQUEST);
  // RC300 family, heating circuit 1
  Bytes rc{0x90, 0x00, 0xFF, 0x00, 0x01, 0xA5, 0x80, 0x00, 0x01, 0x27, 0x16, 0x00, 0x27, 0x2A, 0x05, 0xA0,
           0x02, 0x03, 0x03, 0x05, 0xA0, 0x05, 0xA0, 0x00, 0x00, 0x11, 0x01, 0x02, 0xFF, 0xFF, 0x00, 0x9A};
  CHECK(num(rc, Num::HC1_ROOM_SET, 19.5f));
  CHECK(num(rc, Num::HC1_FLOW_SET, 22));
  CHECK(state(rc, Num::HC1_ROOM_TEMP) == Value::NO_SENSOR);
  CHECK(state(rc, Num::HC2_FLOW_SET) == Value::ABSENT);
  rc[9] ^= 0x01;
  CHECK(parse(rc.data(), rc.size(), t) == ParseResult::BAD_CRC);

  // --- Built from the GB125/MC110 documentation ---
  Bytes e4{0x08, 0x00, 0xE4, 0x00};
  e4.resize(4 + 27, 0);
  uint8_t *d = e4.data() + 4;
  d[1] = 0x20; d[2] = '0'; d[3] = 'H';
  d[4] = 0x00; d[5] = 0xCB;
  d[6] = 60; d[7] = 0x02; d[8] = 0x3A;
  d[10] = 100; d[11] = 0x03;
  d[19] = 0x01; d[20] = 0xF4;
  e4 = with_crc(e4);
  CHECK(num(e4, Num::BOILER_TEMP, 57.0f));
  CHECK(num(e4, Num::BOILER_TEMP_SET, 60));
  CHECK(num(e4, Num::FLAME_CURRENT, 50.0f));
  CHECK(num(e4, Num::STATUS_NUMBER, 203));
  CHECK(bit(e4, Bit::BURNER));
  CHECK(state(e4, Num::EXHAUST_TEMP) == Value::ABSENT);
  CHECK(state(e4, Num::PRESSURE) == Value::NO_SENSOR);
  parse(e4.data(), e4.size(), t);
  CHECK(read_status_code(t, s) && s == "0H");

  // The exhaust temperature is in the follow-up telegram with offset 0x1B
  Bytes e4b = with_crc({0x08, 0x00, 0xE4, 0x1B, 0x01, 0x00, 0x00, 0x00, 0x02, 0x8F, 0x00, 0x00});
  CHECK(num(e4b, Num::EXHAUST_TEMP, 65.5f));
  CHECK(state(e4b, Num::BOILER_TEMP) == Value::ABSENT);

  Bytes e5{0x08, 0x00, 0xE5, 0x00};
  e5.resize(4 + 27, 0);
  d = e5.data() + 4;
  d[2] = 0x35;
  d[10] = 0x00; d[11] = 0x30; d[12] = 0x39;
  d[13] = 0x02; d[14] = 0x49; d[15] = 0xF0;
  e5 = with_crc(e5);
  CHECK(num(e5, Num::BURNER_STARTS, 12345));
  CHECK(num(e5, Num::BURNER_MINUTES, 150000));
  CHECK(bit(e5, Bit::FAN) && bit(e5, Bit::OIL_PREHEATER) && bit(e5, Bit::BOILER_PUMP));
  CHECK(!bit(e5, Bit::IGNITION) && !bit(e5, Bit::CIRCULATION_PUMP));

  CHECK(num(with_crc({0x08, 0x00, 0xD1, 0x00, 0xFF, 0xCE}), Num::OUTDOOR_TEMP, -5.0f));
  CHECK(num(with_crc({0x08, 0x00, 0xD1, 0x00, 0xFF, 0xFF}), Num::OUTDOOR_TEMP, -0.1f));
  CHECK(state(with_crc({0x08, 0x00, 0xD1, 0x00, 0x80, 0x00}), Num::OUTDOOR_TEMP) == Value::NO_SENSOR);

  Bytes bf{0x08, 0x00, 0xBF, 0x00};
  bf.resize(4 + 24, 0);
  bf[4] = 0x08; bf[5] = 0x85;
  Bytes ok = with_crc(bf);
  parse(ok.data(), ok.size(), t);
  CHECK(read_fault(t, s) && s == "none");
  bf[7] = 0x0A; bf[8] = 0x11; bf[9] = 0x0A; bf[10] = '6'; bf[11] = 'A'; bf[12] = 0x02; bf[13] = 0x41;
  bf = with_crc(bf);
  parse(bf.data(), bf.size(), t);
  CHECK(read_fault(t, s) && s == "6A 577 (class 10)");

  // Random garbage must never read out of bounds
  srand(1);
  for (int i = 0; i < 2000000; i++) {
    Bytes r(rand() % 40);
    for (auto &x : r) x = rand();
    if (!r.empty()) r[0] = (i & 1) ? 0x08 : 0x10;
    if (r.size() > 2) { static const uint8_t ty[] = {0xE4, 0xE5, 0xE9, 0xD1, 0xBF, 0xFF}; r[1] = 0; r[2] = ty[i % 6]; }
    r = with_crc(r);
    if (parse(r.data(), r.size(), t) != ParseResult::OK) continue;
    float v; bool b;
    for (int k = 0; k < (int) Num::COUNT; k++) read_num(t, (Num) k, v);
    for (int k = 0; k < (int) Bit::COUNT; k++) read_bit(t, (Bit) k, b);
    read_status_code(t, s); read_fault(t, s);
  }

  // --- Simulator: the decoder must read every telegram correctly ---
  ems_sim::BoilerModel model;
  const uint32_t first_start = model.starts();
  float lo = 1000, hi = -1000;
  for (int sec = 0; sec < 3600; sec++) {
    model.step();
    auto f = model.frames();
    lo = std::fmin(lo, model.boiler_temp());
    hi = std::fmax(hi, model.boiler_temp());
    for (auto &x : f) CHECK(parse(x.data(), x.size(), t) == ParseResult::OK);
    CHECK(num(f[0], Num::BOILER_TEMP, std::round(model.boiler_temp() * 10) / 10));
    CHECK(bit(f[0], Bit::BURNER) == model.burner());
    CHECK(num(f[2], Num::BURNER_STARTS, model.starts()));
    CHECK(num(f[2], Num::BURNER_MINUTES, model.minutes()));
    CHECK(num(f[3], Num::DHW_TEMP, 47.8f));
    CHECK(num(f[4], Num::OUTDOOR_TEMP, -3.5f));
    CHECK(num(f[6], Num::HC1_ROOM_SET, 21.0f));
  }
  printf("Simulator, 1 h: %u burner starts, boiler %.1f to %.1f degrees\n", (unsigned) (model.starts() - first_start), lo, hi);
  model.set_fault(true);
  model.step();
  auto ff = model.frames();
  parse(ff[5].data(), ff[5].size(), t);
  CHECK(read_fault(t, s) && s == "6A 577 (class 10)" && !model.burner());

  printf(failed ? "%d failed\n" : "All tests passed\n", failed);
  return failed != 0;
}
