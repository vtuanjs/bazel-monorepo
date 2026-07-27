# WMS Migration Reference

Reference documentation of the current **WMS** system (`apps/wms-service` + `apps/wms-web`), prepared as the basis for a re-platform to **Go + PostgreSQL** (backend) with **Next.js + Ant Design** (frontend, largely unchanged).

| # | Document | What it covers |
|---|----------|----------------|
| 00 | [00-overview.md](./00-overview.md) | Architecture, tech stack, **multi-tenancy model**, module map, cross-cutting conventions, and a migration implications cheat-sheet. **Start here.** |
| 02 | [02-database.md](./02-database.md) | Every MongoDB collection — fields, types, enums, indexes, relationships. The data model to port to Postgres. |
| 03 | [03-api-contract.md](./03-api-contract.md) | Every HTTP endpoint (web + mobile) — method, path, permission, request/response. The contract the Go service must preserve. |
| 04 | [04-pages.md](./04-pages.md) | Every Next.js page/route — purpose, AntD UI, and the backend endpoints each calls. Includes the web→API client setup (headers, auth, tenancy). |
| 05 | [05-migration-plan.md](./05-migration-plan.md) | The WMS re-platform plan — layering, conventions, module build order. |
| 06 | [06-oms-tms-merge-plan.md](./06-oms-tms-merge-plan.md) | Folding **OMS + TMS** into the same unified `wms-service` — entity reconciliation, naming collisions, DB/proto layout, wave sequencing. |

## Key facts to carry into the migration plan
- **Frontend already matches the target** (Next.js 14 + AntD 5 + React Query). The effort is ~90% backend (NestJS/Mongo → Go/Postgres).
- **Tenant = IAM Project**, sent as `X-TENANT-ID`. Warehouse/User/Role/Company are **projected from IAM/OMS/Platform over the broker** — not WMS-owned tables.
- **Inventory** = balance collection; **InventoryTrans** = movement ledger. Replicate sign/mutation rules exactly.
- **Dynamic fields** are driven by `custom.field` + `custom.field.mapping` + `metadata` + `configuration` — design these deliberately in Postgres.
- Each domain ships **both web and mobile** controllers — preserve both surfaces.
