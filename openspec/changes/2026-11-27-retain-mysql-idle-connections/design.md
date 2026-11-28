# MySQL idle connection reuse

## Context
Phase 3.6 candidate checks R057 and R058 use HTTP windows and measured database initialization counts.

## Decisions

### D01. Retain up to 10 idle connections
- 选了什么: Match the existing limit of 10 open connections.
- 放弃了什么: Increasing the open limit.
- 代价由谁承担: MySQL may retain up to five extra idle connections per process.

### D02. Preserve connection lifetime
- 选了什么: Retain the 30 minute connection lifetime and verify connection identities.
- 放弃了什么: Changing lifetime, caching, or transactions.
- 代价由谁承担: Local verification repeats the HTTP and Worker measurements.

## Interfaces
Preserve existing HTTP contracts and configuration.

## Data Model
No schema, index, transaction or audit model changes.

## Migration Plan
No data migration. The previous limit is restored by reverting the idle limit.

## Risks / Trade-offs
Idle connections remain bounded by the existing open limit. Assess latency, throughput, errors, and initialization counts together.
