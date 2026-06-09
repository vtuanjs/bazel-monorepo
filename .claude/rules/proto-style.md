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

## Date and Time Fields

Always use `google.protobuf.Timestamp` for date/time fields such as `created_at`, `updated_at`, `deleted_at`, etc. Never use `string` or `int64` for timestamps.

```proto
import "google/protobuf/timestamp.proto";

message User {
  string id = 1;
  string name = 2;
  google.protobuf.Timestamp created_at = 3;
  google.protobuf.Timestamp updated_at = 4;
}
```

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
