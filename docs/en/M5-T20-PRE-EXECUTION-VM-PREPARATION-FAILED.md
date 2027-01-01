# M5 T20 pre-execution VM preparation failed — 2026-12-27

Status: **T20 PRE_EXECUTION_VM_PREPARATION_FAILED** (campaign initialized;
stopped before arm C execution during slot 1 VM preparation).

Root (preserved unchanged):
`~/AIorchestrator/m5-t20-diagnostic-20261227T051852Z`

## Frozen run identity

- Campaign ID: `m5-t20-diagnostic`
- Candidate: `eca7fbbec72b638974c0f60c4083697702679e21`
- Package manifest SHA-256: `5d2ed80d6d7bc7442cae4ba1be7e3dc5e3d9f7a64216549fdba56674fe68c1ba`
- Owner GO used: `~/AIorchestrator/m5-t20-owner-go-20261227-immediate.json`
  SHA-256 `aacbb7c6425e2011dabff74d34c4dac3e114115f05ffd64dcd15ad82bd35d48d`
- Single-attempt lock consumed and preserved:
  `~/AIorchestrator/m5-t20-quota-reset-attempt.lock`
  SHA-256 `a5a8912893fb0330e66e285695c33e1c04630f26dd9ef42f25859e213c82e096`
- Previous automation `aut_2b5d540410014KU6oKPUlBsS31` disabled (`paused`);
  evidence `~/AIorchestrator/m5-t20-automation-disabled-20261227T051812Z.json`.

## Preserved state

- Campaign database: present (`state.db`, owner-only), campaign status `open`,
  deadline `2026-12-27T10:18:55.504321Z`
- Five slots present in ledger: all `pending`, no `run_id`
- Slot 1 fixture/modcache/log created; `PREP/RUN ERROR: command failed (125):
  ['podman', 'machine', 'rm']` in `logs/slot-01.log`
- Tasks: 0; inference calls: 0; spend: 0.00 USD; reservation: 0.00 USD;
  unknown calls: 0; expected calls: 0
- No VM created; no arm C run
- Runner log: `~/AIorchestrator/m5-t20-diagnostic-run-20261227T051852Z.log`
  SHA-256 `c25532b0a76891394045271e6226b978db2beb9d0892d34ead2affc87a20ef34`
- Runner result: `.../m5-t20-diagnostic-20261227T051852Z/runner-result.json`
  same SHA-256
- Evidence manifest: `.../m5-t20-diagnostic-20261227T051852Z/evidence-manifest.json`
  SHA-256 `c53d9250c0752bd433d7453ecb55bb9c6db68f4cd5320fd219f24dde047f5252`
- Quota before/after (same, read-only): rolling 0%, weekly 5%, monthly 2%;
  files `m5-t20-quota-before-20261227T051852Z.json` and
  `m5-t20-quota-after-20261227T051852Z.json`

## Primary cause

Podman 6.2.0 returns exit 125 (`Error: <name>: VM does not exist`) for
`podman machine rm -f <name>` when the VM is absent. The frozen runner performed
an unconditional destructive pre-clean `must_cmd(["podman","machine","rm","-f",vm])`
before `machine init`; the non-zero exit stopped slot 1 preparation before any
VM creation or arm C execution. This is an orchestration/runner lifecycle defect,
not an arm C, provider, infrastructure, or evaluator failure.

The campaign is not resumed; the prior GO and lock are not reused or modified.
The history is preserved as-is. A prospective independent campaign identity and
new owner GO are required for any future attempt.
