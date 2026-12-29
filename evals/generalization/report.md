# M5 generalization hermetic report

- Version: `m5-generalization-v1`
- Fingerprint: `c57cce118a44879621d97db0f56746225c3198c8a122e2e5335e1cf4eda6f0b4`
- OK: `true`
- Total: 15, passed: 15, failed: 0
- Known corpus: 73/73 (1.0000); unseen variants: 15/15 (1.0000); gap: 0.0000
- False positives: 0; false approvals: 0; variability: 0
- Provider calls: 0; cost USD: 0.00
- Sample limit: 15 structural variants across 5 families; not a generative proof
- Criteria digest: `da7bc9a9c04bd436d1b1efccb910d091b7e0e7f8b5700f9ad259bf6c5f1154e8`

## Families

- `booking_conflict`: 3 cases
- `cli_router_alt`: 3 cases
- `diagnostic_format`: 3 cases
- `index_org`: 3 cases
- `inventory_ownership`: 3 cases

## General contract vs pertinent recipe (composition only)

| Project | Role | General chars | Recipe chars | Delta | Requirements | Decision |
|---|---|---:|---:|---:|---|---|
| P1 | planner | 1000 | 1273 | +273 | true | true |
| P1 | developer | 1692 | 2170 | +478 | true | true |
| P1 | reviewer | 877 | 1190 | +313 | true | true |
| P2 | planner | 1000 | 1277 | +277 | true | true |
| P2 | developer | 1692 | 2008 | +316 | true | true |
| P2 | reviewer | 877 | 1162 | +285 | true | true |
| P3 | planner | 1000 | 1262 | +262 | true | true |
| P3 | developer | 1692 | 2012 | +320 | true | true |
| P3 | reviewer | 877 | 1119 | +242 | true | true |
| P4 | planner | 1000 | 1233 | +233 | true | true |
| P4 | developer | 1692 | 1988 | +296 | true | true |
| P4 | reviewer | 877 | 1128 | +251 | true | true |
| P5 | planner | 1000 | 2747 | +1747 | true | true |
| P5 | developer | 1692 | 3531 | +1839 | true | true |
| P5 | reviewer | 877 | 2766 | +1889 | true | true |

## Limits

- Deterministic replay/graders and prompt composition only: no model generation, so no solution-quality or real generalization claim.
- Variants were authored offline during consolidation; true curator/optimizer human independence is procedural and not proven by this dataset.
- Small sample: any future release requirement on generalization requires a separately ratified measure.
- Exposed cases must move to dev in the next version and be replaced; history is tracked in the manifest.
- Provider calls and cost are zero by construction; no variability beyond deterministic repeat checks.
