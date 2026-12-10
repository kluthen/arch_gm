// The Formats (screens/game, Formats).
// @test-link [[entity_ui_game_store]]
// @test-link [[specification_ui_v03_formats]]
import { describe, expect, it } from "vitest";
import {
  achievedSpeed,
  amount,
  count,
  countOf,
  decimalPosition,
  estimateMark,
  invoicing,
  invoicingParts,
  isZeroAmount,
  signedAmount,
  timeLeft,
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

  it("write v0.3's signed amounts and estimate mark from the server's string", () => {
    expect(signedAmount("490.00", "USD")).toBe("+$490.00");
    expect(signedAmount("-600.00", "USD")).toBe("−$600.00");
    expect(signedAmount("3000", "USD")).toBe("+$3,000.00");
    expect(signedAmount("0.00", "USD")).toBe("$0.00");
    expect(isZeroAmount("0.00")).toBe(true);
    expect(isZeroAmount("-0.00")).toBe(true);
    expect(isZeroAmount("0.01")).toBe(false);
    expect(estimateMark(true)).toBe("estimate");
    expect(estimateMark(false)).toBeNull();
  });

  it("write an upcoming row's date as its UTC date, in every zone", () => {
    // The 00:00 UTC instant's own date, never the browser zone's day before.
    expect(gameDate("2027-01-29T00:00:00Z")).toBe("Fri 2027-01-29");
    const zone = process.env.TZ;
    try {
      for (const tz of ["America/Los_Angeles", "Pacific/Kiritimati", "UTC"]) {
        process.env.TZ = tz;
        expect(gameDate("2027-01-29T00:00:00Z")).toBe("Fri 2027-01-29");
      }
    } finally {
      if (zone === undefined) delete process.env.TZ;
      else process.env.TZ = zone;
    }
  });

  it("write v0.3's counts and an account's invoicing", () => {
    expect(countOf(1, "account")).toBe("1 account");
    expect(countOf(3, "account")).toBe("3 accounts");
    expect(countOf(1, "user")).toBe("1 user");
    expect(countOf(1200, "user")).toBe("1,200 users");
    expect(countOf(1, "ticket")).toBe("1 support ticket");
    expect(countOf(3, "ticket")).toBe("3 support tickets");
    expect(countOf(1, "spare")).toBe("1 spare");
    expect(countOf(2, "spare")).toBe("2 spares");
    expect(countOf(1, "mention")).toBe("1 mention");
    expect(countOf(4, "mention")).toBe("4 mentions");
    expect(countOf(1, "refund")).toBe("1 refund");
    expect(countOf(2, "refund")).toBe("2 refunds");
    expect(countOf(10, "customer")).toBe("10 customers");
    expect(invoicing("quarterly", 60)).toBe("Quarterly, net 60");
    expect(invoicing("monthly", 0)).toBe("Monthly, net 0");
    expect(invoicing("annual", 30)).toBe("Annual, net 30");
    expect(invoicing("biennial", 30)).toBe("biennial, net 30");
    // In parts, for a screen marking the payment terms or an unknown period.
    expect(invoicingParts("quarterly", 60)).toEqual({
      lead: "",
      invoicing: "Quarterly",
      known: true,
      between: ", ",
      terms: "net 60",
      tail: "",
    });
    expect(invoicingParts("biennial", 1200)).toMatchObject({
      invoicing: "biennial",
      known: false,
      terms: "net 1,200",
    });
  });

  it("write the time left before a deadline, following the clock, rounded down", () => {
    const deadline = "2027-02-04T09:00:00Z";
    expect(timeLeft(deadline, "2027-02-01T09:45:30Z")).toBe("2 d 23 h 14 min left");
    expect(timeLeft(deadline, "2027-02-03T08:55:00Z")).toBe("1 d 0 h 5 min left");
    expect(timeLeft(deadline, "2027-02-03T09:45:30Z")).toBe("23 h 14 min left");
    expect(timeLeft(deadline, "2027-02-04T08:00:00Z")).toBe("1 h 0 min left");
    expect(timeLeft(deadline, "2027-02-04T08:45:55Z")).toBe("14 min 05 s left");
    expect(timeLeft(deadline, "2027-02-04T08:59:18Z")).toBe("42 s left");
    expect(timeLeft(deadline, deadline)).toBe("deadline reached");
    expect(timeLeft(deadline, "2027-02-04T09:00:01Z")).toBe("deadline reached");
  });

  it("place an amount on a chart's axis without writing it", () => {
    expect(decimalPosition("1262.87")).toBe(1262.87);
    expect(decimalPosition("-12.00")).toBe(-12);
    expect(() => decimalPosition("4e3")).toThrow(RangeError);
  });
});
