import { fromJson, fromJsonString, toJson, toJsonString } from "@bufbuild/protobuf";
import type { JsonObject, JsonValue } from "@bufbuild/protobuf";
import { ValueSchema } from "@bufbuild/protobuf/wkt";
import type { Value } from "@bufbuild/protobuf/wkt";

/** Wrap a plain JS value (number/string/bool/array/object) as a protobuf Value. */
export function jsToValue(v: JsonValue): Value {
  return fromJson(ValueSchema, v);
}

/** Unwrap a protobuf Value to a plain JS value (undefined when unset). */
export function valueToJs(v?: Value): JsonValue | undefined {
  if (!v) return undefined;
  return toJson(ValueSchema, v);
}

/**
 * Helpers to bridge the rule engine's `google.protobuf.Value` / `Struct` fields
 * (used for default outputs, rule outputs, and evaluation facts) to/from the
 * JSON text the forms edit. All throwing parsers surface a single friendly
 * "invalid JSON" message via the form validator.
 */

/** Render a protobuf Value as compact JSON text (empty string when unset). */
export function valueToText(value?: Value): string {
  if (!value) return "";
  return toJsonString(ValueSchema, value);
}

/** Render a protobuf Value as pretty JSON for read-only display. */
export function valueToPretty(value?: Value): string {
  if (!value) return "-";
  return toJsonString(ValueSchema, value, { prettySpaces: 2 });
}

/** Parse JSON text into a Value, or `undefined` when blank. Throws on bad JSON. */
export function parseValueText(text: string): Value | undefined {
  const trimmed = text.trim();
  if (!trimmed) return undefined;
  return fromJsonString(ValueSchema, trimmed);
}

/**
 * Parse a JSON object into a plain object (used for evaluation facts — the
 * `google.protobuf.Struct` field is represented as a JsonObject). Throws when
 * the text is not a JSON object.
 */
export function parseFactsText(text: string): JsonObject {
  const trimmed = text.trim();
  if (!trimmed) return {};
  const parsed: unknown = JSON.parse(trimmed);
  if (parsed === null || typeof parsed !== "object" || Array.isArray(parsed)) {
    throw new Error("facts must be a JSON object");
  }
  return parsed as JsonObject;
}

/** True when the text is blank or parseable as a JSON Value. */
export function isValidValueText(text: string): boolean {
  try {
    parseValueText(text);
    return true;
  } catch {
    return false;
  }
}

/** True when the text is blank or parseable as a JSON object (facts). */
export function isValidStructText(text: string): boolean {
  try {
    parseFactsText(text);
    return true;
  } catch {
    return false;
  }
}

/** Parse a CEL scalar literal (number, single/double-quoted string, bool) to a
 *  JS value; `undefined` when it isn't a recognizable literal (e.g. an
 *  identifier or sub-expression on the right-hand side). */
function parseCelLiteral(raw: string): unknown {
  const t = raw.trim();
  if (t === "true") return true;
  if (t === "false") return false;
  if (/^-?\d+(?:\.\d+)?$/.test(t)) return Number(t);
  const str = t.match(/^'((?:[^'\\]|\\.)*)'$/) ?? t.match(/^"((?:[^"\\]|\\.)*)"$/);
  if (str) return str[1].replace(/\\(.)/g, "$1");
  return undefined;
}

/** Nudge a literal so the generated fact actually satisfies its comparison
 *  (e.g. `amount > 1000000` → 1000001), mirroring the structured-clause path. */
function adjustLiteralForOp(value: unknown, op: string): unknown {
  if (typeof value === "number") {
    if (op === ">") return value + 1;
    if (op === "<") return value - 1;
  }
  return value;
}

/** Assign `value` at a dotted path (`cart.total` → `{ cart: { total } }`). */
function setPath(
  target: Record<string, unknown>,
  path: string,
  value: unknown,
): void {
  const parts = path.split(".");
  let cur = target;
  for (let i = 0; i < parts.length - 1; i++) {
    const k = parts[i];
    if (typeof cur[k] !== "object" || cur[k] === null) cur[k] = {};
    cur = cur[k] as Record<string, unknown>;
  }
  cur[parts[parts.length - 1]] = value;
}

// `field <op> <literal>` — op precedence-ordered so `>=`/`<=` win over `>`/`<`.
const CMP_RE =
  /([A-Za-z_]\w*(?:\.\w+)*)\s*(>=|<=|==|!=|>|<)\s*('(?:[^'\\]|\\.)*'|"(?:[^"\\]|\\.)*"|-?\d+(?:\.\d+)?|true|false)/g;
// `field in [ ... ]` — pick the first list element as the example.
const IN_RE = /([A-Za-z_]\w*(?:\.\w+)*)\s+in\s+\[([^\]]*)\]/g;

/**
 * Best-effort example facts from a raw CEL condition (Advanced mode rules carry
 * no structured clauses). Extracts `field <op> literal` and `field in [...]`
 * patterns and produces a fact per referenced field, nudged so the example
 * satisfies the condition. Field-to-field or function comparisons it can't turn
 * into a literal are skipped; the result may be empty.
 */
export function buildFactsFromExpr(expr: string): Record<string, unknown> {
  const facts: Record<string, unknown> = {};
  if (!expr?.trim()) return facts;

  for (const m of expr.matchAll(CMP_RE)) {
    const [, field, op, rawLit] = m;
    const lit = parseCelLiteral(rawLit);
    if (lit === undefined) continue;
    setPath(facts, field, adjustLiteralForOp(lit, op));
  }

  for (const m of expr.matchAll(IN_RE)) {
    const [, field, body] = m;
    const first = body.split(",")[0]?.trim();
    if (!first) continue;
    const lit = parseCelLiteral(first);
    if (lit !== undefined) setPath(facts, field, lit);
  }

  return facts;
}
