# Contributing

Thank you for contributing to the vtuanjsorg monorepo!

## PR workflow

1. Create a branch from `main`: `git checkout -b <type>/<description>`
2. Make your changes and commit using [Conventional Commits](#conventional-commits)
3. Open a PR — CODEOWNERS will automatically request reviews from the right team(s)
4. Address review feedback
5. Squash and merge after approval

## Branch naming

```
feat/<description>     # New feature
fix/<description>      # Bug fix
chore/<description>    # Maintenance, dependencies, tooling
docs/<description>     # Documentation only
refactor/<description> # Refactoring without behavior change
```

Examples:
- `feat/payments-refunds`
- `fix/api-gateway-timeout`
- `chore/bump-go-1.25`

## Conventional commits

Format: `<type>(<scope>): <description>`

```
feat(payments): add refund endpoint
fix(identity): handle expired tokens correctly
chore(deps): bump goose to v3.20
docs(arch): update migration section
```

Types: `feat`, `fix`, `chore`, `docs`, `refactor`, `test`, `ci`

## Cross-team changes

For changes that affect multiple teams (proto changes, shared library updates):
1. Open an ADR in `docs/adr/` describing the change
2. Get approval from all affected team CODEOWNERS
3. Coordinate rollout order if needed

See [TEAM_OPERATIONS.md](docs/TEAM_OPERATIONS.md) for detailed cross-team coordination.

## Local verification before PR

```bash
just check        # Bazel build + test
pnpm --filter=@vtuanjsorg/web typecheck
./scripts/doctor.sh
```
