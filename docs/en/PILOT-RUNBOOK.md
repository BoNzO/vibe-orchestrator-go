# Private mono-host pilot runbook

Use the Darwin ARM64 bundle on one Mac with a dedicated ARM64 Podman machine.
Operate one run at a time. Keep the installation prefix, state, signing key and
backup destination separate. The dashboard stays on loopback.

1. From the clean release commit, build with Go 1.27.5. Set
   `VIBE_PILOT_SIGNING_KEY` to an existing owner-controlled private key and
   `PILOT_IMAGES_FILE` to a two-line inventory, one line per role (`developer`,
   `verifier`) in the form `role=registry/repo@sha256:<digest>,sha256:<image-id>`.
   A tag before `@sha256:` is optional and is preserved in the signed inventory.
   Podman pulls and inspects the image by digest. Record both digests from the
   actual Linux ARM64 images. Run `make pilot-dist`.
2. From a trusted operator copy of `vibe-pilot`, run
   `vibe-pilot verify --bundle "$bundle" --trusted-key "$pub"` and
   `vibe-pilot install --bundle "$bundle" --prefix "$prefix" --trusted-key "$pub"`.
   Obtain the public key independently of the bundle. Keep the private key
   outside the installation and the VM share. If generating a new key, use
   `vibe-pilot keygen --out "$keys"` once and pin the resulting `pilot-key.pub`.
3. Run `vibe-pilot setup --request setup.json --trusted-key "$pub"`. Use an
   absolute local source repo path, full baseline commit, a fresh destination
   and run ID, the verified installed bundle, protected tests and criteria,
   and equivalent `phaseb.Config` fields for the dedicated machine and
   synthetic or personal profile. The command returns the new `share` and
   `host` paths. Use a dedicated machine configured to mount that exact share
   at `/fence`. A restart preserves the VM's configured mount source. If that
   source points to a different directory, prepare a machine with a new name
   and the correct mount before finalizing. Preserve existing machines and
   state. Run `vibe-pilot finalize --state-root "$state"`. For a real
   profile supply the host credential file before finalizing. Keep it
   outside the share with mode `0600`. Setup and finalize make no inference call.
4. Create a private preflight request with `config_path`, `bundle_dir` and a
   positive `min_free_bytes`. Use the finalized lifecycle config. If the
   images are missing, run the explicitly networked
   `vibe-pilot provision-images --request preflight.json --trusted-key "$pub"`
   with approval to pull from the listed registries. It uses the same guest
   store as lifecycle. Then run
   `vibe-pilot preflight --request preflight.json --trusted-key "$pub"`.
   The full preflight is for a fresh fixture. `vibe lifecycle --check`
   validates the configuration separately from the VM probe.
5. On explicit GO, use the installed `vibe` with
   `lifecycle --config "$state/lifecycle.json" --plan --authorize-provider`
   for the personal profile. For the synthetic profile omit authorization.
   Review the plan and use `vibe approve` with the explicit approval ID
   and `storage.path: state.db` from the generated YAML. Then run
   `lifecycle --config "$state/lifecycle.json" --run`. Both real actions
   require the built-in quota preflight. Compare the delivery manifest to
   the final candidate and inspect the journal before the next admission.
6. Stop the lifecycle and let its effects settle before backup. Run
   `vibe-pilot backup --state-root "$state" --dest "$checkpoint"` and
   record the reported manifest digest in a separate trusted location.
   Run `verify-backup --dir "$checkpoint"` and compare the manifest digest
   against that record. Resume the original state with `resume-admissions`
   only after checking the journal. `restore --backup "$checkpoint" --dest
   "$restore"` creates an archive for inspection and verification. Its
   configs retain the original absolute paths as evidence. Restored state
   is never eligible for inference or restart under the original identity.
7. For compatible binary rollback, keep the current state suspended and
   specify the pinned key, install prefix, prior installed version and
   current `--state-root` to `rollback`. Use the returned version directory
   to select the binary. If the schema differs or effects are uncertain,
   keep the original state and checkpoint. Recovery into a runnable
   deployment after schema change requires a separate qualified procedure.

On incident, stop the lifecycle, revoke the provider credential upstream and
preserve the state, journals and evidence. Keep admissions suspended while
there are unresolved effects. Never replay requests based on a backup.
