# M5 R49 P5-only owner decision — GO and standing authorization through GO LIVE

Status: final owner decision recorded on 2026-12-22 (UTC). The owner confirmed
explicit GO for the frozen R49 P5-only package (`3265d28` candidate, `d09d890`
freeze package) for only the single C-only P5 slot, and further directed:
**"Procedi senza chiedermi più autorizzazioni, considera che voglio autorizzare
tutte le iterazioni e tutti gli slot necessari per arrivare al GO LIVE."**
This records standing owner authorization for all subsequent frozen-package
iterations and all slots (P5-only if needed, then the final C-only 15-slot
qualification P1–P5 ×3) required to reach GO LIVE, subject to every frozen
protocol preflight/probe/accounting/cap gate and truthful evidence. Release
becomes GO LIVE only if the independent signed C-only evaluation reaches the
frozen >=135/150 criteria threshold and all applicable security/recovery gates
are green with recorded evidence. Until then release remains **NO-GO**.

R48/R47/R46/R45 P5-only closed FAIL and preserved (never resumed/reused); R44
P3-only closed PASS and preserved; R43 was never run (owner NO-GO); R42/R41/
R40/R39/R38/R37/R36 closed FAIL and preserved; R35 P2-only closed PASS and
preserved; R34 was never run; R33/R32/R31/R30/R29/R28/R27/R26/R25/R24/R23 are
closed and preserved; R22 remains closed and preserved; R21/R20/R19 remain
stopped/untouched; R18 and historical evidence remain unchanged; no historical
probe/result is reused and no A/B is authorized.

## R49 P5-only authorization

- Campaign/root: `m5-measured-r49` / `~/AIorchestrator/m5-measured-r49/20261223T050000Z`.
- Run: `r49-s01-p5-r1-c`, slot 1 `P5-R1-C`, fresh fixture/VM
  `vibe-m5r49-s01`; no P1/P2/P3/P4 slot, no A/B.
- Caps: campaign/per-run **1.00 USD**; token caps `16000000`/`393216`;
  `max_attempts=2` productive; deadline 2 hours; unknown cost fails closed.
- Post-GO gates: fresh R49 probe v3 both models (`opencode-go/deepseek-v4.1-flash`,
  `opencode-go/claude-haiku-5-5`), live capacity >=80 GiB, Podman policy only
  stopped default + stopped R12, persistent baseline/config/order/cap/policy/
  binary/helper/evaluator verification. Any failure blocks the slot.
- Fix under test: R48 task 2 developer reasoning saturation fixed by DeepSeek
  low reasoning variant (`variants.low.reasoningEffort=low` + `--variant low`
  for deepseek-v4.1-flash only, I191), plus staged tasks-only outline/canonical
  PRD requirements/pretty outline/bounded concise detail contract/retries
  (I182/I190) and all prior candidate fixes.

## Approved artifact digests

| Artifact | Value |
|---|---|
| Code candidate | `3265d2843b4c805aefb1921bf1c2bf86b309bbff` (`3265d28`, gate GREEN, coverage 80.0%, 185 invariants) |
| Freeze package commit | `d09d890` |
| Protocol body / file | `3d70f7f69877d34ab6cf820dfe3f03c2f7c835511b8d81d241eee13aae59e21b` / `bc932a0d4eba2415423095300695c8de8f44caf89307f0c6c869a3dcec1dce14` |
| Freeze record | `aa9e4a53fbdfe879e758b47986da665d77802ac00c86253e8c1528fae2066815` |
| Capacity plan | `9ae456ca60c61cac8e582def4faf05e370992e890594e05c6d97d510cdbf19bf` |
| Runner / renderer / package test | `30f648158f47f549bcf1c8f8113e2edb55f2c2ddb762c0057faeb15fa51bf441` / `ee9a98477d33509a884556263a79a40a885ee8d50e5de898e81bc35660086031` / `3e4e27f8f37cb166fb5ec3cd633473426965059180c74dcce0ce817f8e140cf5` |
| Policy / probe / order | `98f42d97497cbda440389c476c6274cae4bfbd38ca503fa24ac68ded7b98ad93` / `ce692b6f2fda3e46b36388b81a4c9f0823d4108aeffa6665deaf9c939a60de28` / `d95be730a194db93c14066ab9d8fa0d9f9a45975b8f80dbf436cf897e8dedb85` |
| Configs manifest / sha256 | `d4c90f3fe23acea60ce4eca94c1f1f9ffcfbfe6ce5ae3c99477cc2cf9afc95bf` / `d5e7525d4a126f2da0038f8fac02261b06a0693822eb670e2cc877c8ae961193` |
| Host / guest / relay | `025215ead19f0f11dcd3fe0c723242766a5032fd8145c59d8389c6e600593e58` / `fb869f4338494e859797d9f8cccb58d69a671ace4f4d984e78dde916aaf2c58a` / `3f585017e6c1fea4be333d5f72fa8feef5aedcccd6ff8bef347e941b5544e132` |
| Protected helper / evaluator | `8b1bbf684da3178a5292108d0315d2ec7b8fd09e70441af6768663c65cbc1049` / `7baffd04a998e4a28e85f1ccde8aa5a4ff64536e34dbc92a1dd72cbc68b4a592` (signed, unchanged) |
