import { describe, expect, it } from "vitest";

import { buildFactsFromExpr } from "./value";

describe("buildFactsFromExpr", () => {
  it("nudges a numeric greater-than threshold so the example matches", () => {
    expect(buildFactsFromExpr("amount > 1000000")).toEqual({ amount: 1000001 });
  });

  it("nudges a numeric less-than threshold downward", () => {
    expect(buildFactsFromExpr("amount < 100")).toEqual({ amount: 99 });
  });

  it("uses the literal as-is for >= and <=", () => {
    expect(buildFactsFromExpr("amount >= 50")).toEqual({ amount: 50 });
    expect(buildFactsFromExpr("amount <= 50")).toEqual({ amount: 50 });
  });

  it("expands a dotted field into a nested object", () => {
    expect(buildFactsFromExpr("cart.total > 100")).toEqual({
      cart: { total: 101 },
    });
  });

  it("extracts a single-quoted string equality", () => {
    expect(buildFactsFromExpr("tenant == 'org-A'")).toEqual({ tenant: "org-A" });
  });

  it("extracts a boolean equality", () => {
    expect(buildFactsFromExpr("active == true")).toEqual({ active: true });
  });

  it("picks the first element of an `in` list", () => {
    expect(buildFactsFromExpr("tenant in ['org-A', 'org-B']")).toEqual({
      tenant: "org-A",
    });
  });

  it("handles a multi-clause condition joined by &&", () => {
    expect(
      buildFactsFromExpr("amount > 1000000 && tenant == 'org-A'"),
    ).toEqual({ amount: 1000001, tenant: "org-A" });
  });

  it("skips field-to-field comparisons it cannot turn into a literal", () => {
    expect(buildFactsFromExpr("price > total * 0.10")).toEqual({});
  });

  it("returns an empty object for a blank expression", () => {
    expect(buildFactsFromExpr("")).toEqual({});
    expect(buildFactsFromExpr("   ")).toEqual({});
  });
});
