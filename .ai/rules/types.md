---
paths:
  - 'resources/js/types/**'
---

# Types

## Organize handwritten types by domain
Keep shared vocabulary first in each domain file. Re-export handwritten domain modules from `types/index.d.ts` when introducing them and consume them with `import type { ... } from '@/types'`.

## Maintain shared and generated contracts
Reserve `global.d.ts` for framework augmentation. Keep `InertiaConfig.sharedPageProps` and `flashDataType` aligned with the server, including transient two-factor payloads. Never hand-edit or redeclare generated contracts; run `go run . frontend:generate`.
