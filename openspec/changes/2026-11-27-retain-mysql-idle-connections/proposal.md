# MySQL idle connection reuse

## Why
The local candidate saturated at concurrency 10 for status queries. MySQL recorded roughly 44,000 connection initialization statements.

## What Changes
Align the idle limit of 5 connections with the current open limit of 10.

## Out of Scope
- Schema migrations and indexes.
- HTTP behavior, authorization, audit, and durability.
- Worker concurrency, scoring delay, or caches.

## Alternatives Considered

| Option | Decision |
| --- | --- |
| Increase the open limit | Keep the current database concurrency budget and measure idle reuse first. |

## Capabilities

Extend platform-foundation with a bounded connection reuse requirement.

## Capability–Scenario Map

| Capability | Scope | Requirements | Scenarios |
| --- | --- | --- | --- |
| `platform-foundation` | Reuse and existing failure behavior | 1 | 5 |

## Failure Path Coverage

Preserve validation 400, role restriction 403, resource isolation 404, and dependency failure 503.

## Success Criteria

- Reacquire the same 10 connection identities in a real isolated MySQL.
- Confirm scoped behavior, auditing, and persistence.
- Preserve raw comparable performance measurements.
