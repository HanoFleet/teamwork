## 0. Baseline

- [ ] 0.1 Verify the candidate source SHA and connection initialization counts. verify: inspect the frozen source and SQL digests.

## 1. Connection reuse

- [ ] 1.1 Match the idle and open limits. verify: acquire, release, and reacquire 10 real connections.
- [ ] 1.2 Check denial paths, Worker, audits, and comparable performance. verify: retain commands, exit codes, and raw samples.

## 完成定义

Validate the change, run the scoped checks, and keep evidence for independent signoff.
