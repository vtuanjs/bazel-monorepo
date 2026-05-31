# pkg-auth

Shared authentication primitives consumed by all services that need token validation.

**Owner:** @vtuanjsorg/identity
**Stability:** Stable public API — breaking changes require coordination with all consumer teams.

## Usage

```go
import auth "github.com/vtuanjsorg/monorepo/libs/go/pkg-auth"

validator := &auth.NoOpValidator{} // Replace with JWTValidator in production
claims, err := validator.Validate(token)
```

## Stability commitment

This package follows semver-like stability:
- Adding new fields to Claims: backwards compatible, no notice needed
- Changing method signatures: requires ADR and coordination with all consumers
- Removing methods: not permitted without deprecation period
