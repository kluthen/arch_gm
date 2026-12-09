// The Formats (screens/game, Formats).
// @test-link [[entity_ui_game_store]]
import { describe, expect, it } from "vitest";
import {
  achievedSpeed,
  amount,
  count,
  decimalPosition,
  fieldValues,
  gameDate,
  gameMinute,
  gameInstant,
  localTime,
  memory,
  minuteInstant,
  percent,
  percentRange,
  rowTime,
  wholeNumber,
  shortTime,
  speed,
  utcOffset,
} from "../src/format";

describe("the formats", () => {
  it("write instants", () => {
    expect(gameInstant("2027-01-12T14:20:05Z")).toBe("Tue 2027-01-12 · 14:20:05 UTC");
    expect(gameDate("2027-02-15T00:00:00Z")).toBe("Mon 2027-02-15");
    expect(shortTime("2027-01-12T14:12:00Z", "2027-01-12T20:00:00Z")).toBe("14:12:00 UTC");
    expect(shortTime("2027-01-11T14:12:00Z", "2027-01-12T00:00:01Z")).toBe(
      "Mon 01-11 14:12:00 UTC",
    );
    expect(rowTime("2027-01-12T14:20:05Z")).toBe("01-12 14:20:05");
    expect(minuteInstant("2027-01-20T14:32:59Z")).toBe("Wed 2027-01-20 14:32 UTC");
    expect(localTime("2027-01-12T14:20:05Z", "+01:00")).toBe("15:20");
    expect(localTime("2027-01-12T01:20:05Z", "-05:30")).toBe("19:50");
    expect(utcOffset("+01:00")).toBe("(UTC+01:00)");
    expect(gameMinute("2027-02-15T00:00:00Z")).toBe("Mon 2027-02-15 · 00:00 UTC");
    expect(fieldValues("2027-01-12T15:00:00Z")).toEqual({ date: "2027-01-12", time: "15:00" });
  });

  it("write speeds", () => {
    expect(["1", "10", "100", "1000", "10000"].map(speed)).toEqual([
      "x1",
      "x10",
      "x100",
      "x1,000",
      "x10,000",
    ]);
    expect(achievedSpeed(611.6)).toBe("x612");
    expect(achievedSpeed(41200)).toBe("x41,200");
  });

  it("write amounts from the server's string, without arithmetic", () => {
    expect(amount("1234.50", "USD")).toBe("$1,234.50");
    expect(amount("-12.00", "USD")).toBe("−$12.00");
    expect(amount("1234567.5", "EUR")).toBe("€1,234,567.50");
    expect(amount("0.050000", "GBP")).toBe("£0.05");
    expect(amount("0.125", "USD")).toBe("$0.125");
    expect(amount("49", "USD")).toBe("$49.00");
    expect(() => amount("4e3", "USD")).toThrow(RangeError);
  });

  it("write percentages, memory and counts", () => {
    expect(percent(23.4)).toBe("23%");
    expect(percentRange(18.2, 30.6)).toBe("18 to 31%");
    expect(memory(2048)).toBe("2 GB");
    expect(memory(512)).toBe("512 MB");
    expect(count(1, "customer", "customers")).toBe("1 customer");
    expect(count(10, "customer", "customers")).toBe("10 customers");
    expect(count(1200, "customer", "customers")).toBe("1,200 customers");
    expect(wholeNumber(1250)).toBe("1,250");
    expect(wholeNumber(-12)).toBe("−12");
  });

  it("place an amount on a chart's axis without writing it", () => {
    expect(decimalPosition("1262.87")).toBe(1262.87);
    expect(decimalPosition("-12.00")).toBe(-12);
    expect(() => decimalPosition("4e3")).toThrow(RangeError);
  });
});
