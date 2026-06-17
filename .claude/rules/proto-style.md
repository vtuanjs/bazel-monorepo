---
paths: ["**/*.proto"]
---

# Proto Style Rules

- **Never rename or remove an existing field** — field numbers and names are wire format. Mark unused fields deprecated instead: `string old_phone_number = 1 [deprecated = true];`
- **Add new fields after the last field number.** Never reuse or reorder numbers.
- **Date/time fields** always use `google.protobuf.Timestamp` (never `string`/`int64`) — `created_at`, `updated_at`, `deleted_at`, etc.
- **After editing any `.proto`, run `just proto`** to regenerate Go + TS stubs.
- **After adding a new RPC procedure**, register it in `apps/{service_name}/cmd/api/auth.go` → `proceduleRules` map. Undeclared procedures return `CodeUnimplemented` at runtime. Set the value to `nil` (public), `{}` (any valid JWT), or `[]constants.Role{...}` (role-gated).

```proto
import "google/protobuf/timestamp.proto";

message User {
  string id = 1;
  string name = 2;
  string old_phone_number = 3 [deprecated = true];
  string email = 4;                       // new field after the last number
  google.protobuf.Timestamp created_at = 5;
}
```
