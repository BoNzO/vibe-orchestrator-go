# Hardening design revision 1.2

This directory integrates the 24 documents supplied in `vibe-hardening-v1.2 2` into the current repository. The archive was written against commit `14a1d64e2561810b6f74e220d32d3fd6ccd82030`; its statements that all milestones are pending do not replace the later [M1 technical acceptance](https://github.com/BoNzO/vibe-orchestrator-go/blob/ef603b855a02759d420fe40964b0df80ec0116c4/M1-FINAL-REPORT.md) or the [current status](STATUS.md).

The design records 65 agreed decisions and requirements H01–H20. [The specification](HARDENING-SPEC.md), [decision register](DECISIONS.md), [context glossary](CONTEXT.md), [harness addendum](HARNESS-ADDENDUM.md), [governance addendum](GOVERNANCE-ADDENDUM.md), [conflict register](CONTRACT-CONFLICTS.md), [roadmap](ROADMAP.md), and [release acceptance](RELEASE-ACCEPTANCE.md) describe target behavior. They do not assert that new runtime guarantees are implemented or verified.

The incoming ADRs numbered 0026–0033 collided with existing repository ADRs. They are integrated as ADRs 0029–0036, with references updated. See [the integration and compatibility review](V1.2-INTEGRATION.md) for the complete file mapping, breaking changes, and migration gates. The original A/C benchmark thresholds remain unchanged; the B arm and ablations are diagnostic.
