---
paths: ["**/*.proto"]
---

# Proto Style Rules

## Field Lifecycle

**Never rename or remove an existing field.** Protobuf field numbers and names are part of the wire format and must remain stable.

If a field is no longer used, mark it deprecated instead:

```proto
string old_phone_number = 1 [deprecated = true];
```

## After Editing

Always run `just proto` after editing any `.proto` file to regenerate Go and TypeScript stubs.

## Adding New Fields

Always add new fields **after the last existing field number**. Never reuse or reorder field numbers.

```proto
message User {
  string id = 1;
  string name = 2;
  string old_phone_number = 3 [deprecated = true];
  string email = 4; // new field added after last
}
```
