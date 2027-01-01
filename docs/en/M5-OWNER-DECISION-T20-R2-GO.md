# M5 T20 R2 owner GO — DRAFT — NOT APPROVED

Status: **DRAFT — NOT APPROVED. No live GO is registered by this document.** The real Podman rehearsal R2 is PASS; a new explicit owner GO is still required.

The prior immediate GO and lock for `m5-t20-diagnostic` are consumed and must
not be reused. The prior campaign DB/root remains preserved. In addition, the
real rehearsal for the commentary/lifecycle fix is incomplete (see
M5-T20-PODMAN-REHEARSAL-R2.md); a new explicit owner authorization for one real
VM rehearsal on the final R2 package is required before any live GO.

If later approved, a new explicit owner GO must bind at minimum:

- campaign `m5-t20-diagnostic-r2`, protocol `M5-T20-DIAGNOSTIC`;
- candidate full `eca7fbbec72b638974c0f60c4083697702679e21`;
- package manifest `f322d56a61ef693f197668cf6819d1202f0d8db2b3f7d14b98af899138b753e6`;
- protocol `015661e37792cb34425793a4011407aebb72e7127654bbeb33f29975dbe0514d`;
- runner `b19142f59a0274ad13d6607ed2fb520aaefe32a0c03517ebca5b0db69c4a7f45`;
- policy `04fc42239151bd5654c6f5a19d57c4aca0811ab6438327ce112570a32c8470ad`;
- run order `7e9284f800c0cf7e5e6bb41e1b8b0ec0f7d746e619159779ac2c7351aabbdb81`;
- configs manifest `dbd20546fcddf0eff51f7ef471af1e811ccffd59544c644a9bc6d14cfa7070f9`;
- new R2 root/DB/journal/VM names, new single-attempt lock
  `~/AIorchestrator/m5-t20-diagnostic-r2-attempt.lock`, 5 C-only slots P1–P5,
  caps 5.00/1.00 USD, 5h deadline, quota TTL 900s/margin 10%, ADR 0050/0051,
  R69 preserved.

No automatic scheduling or live campaign is created here.
