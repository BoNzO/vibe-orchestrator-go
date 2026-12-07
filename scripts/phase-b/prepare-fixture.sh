#!/bin/sh
# Create the synthetic source and protected material for the phase-B fixture.
# The source repository lives at $fixture/source, matching tests/phasebinit.
set -eu
fixture=${1:?usage: prepare-fixture.sh DIR}
[ ! -e "$fixture" ] || { echo "fixture exists" >&2; exit 1; }
mkdir -m 700 "$fixture"
mkdir -m 700 "$fixture"/control "$fixture"/stages "$fixture"/records "$fixture"/proofs "$fixture"/run
printf '{"type":"object","required":["schema_version","task_id","verdict"]}\n' > "$fixture"/review.schema.json
chmod 600 "$fixture"/review.schema.json
printf '{"type":"object","required":["schema_version","requirements","tasks"]}\n' > "$fixture"/plan.schema.json
chmod 600 "$fixture"/plan.schema.json
cd "$fixture"
git init -q source
cd source
git config user.email fixture@example.invalid
git config user.name Fixture
mkdir -p scripts docs
mkdir -p ../protected/scripts
cat > ../protected/scripts/check <<'CHECK'
#!/bin/sh
set -eu
printf 'V1_CONTROLLER_IN_VM_OK\n' | cmp - app.txt
CHECK
chmod 700 ../protected/scripts/check
printf 'module example.invalid/fixture\n\ngo 1.23\n' > go.mod
printf 'package fixture\n\nfunc Base() int { return 1 }\n' > fixture.go
printf 'package fixture\n\nimport "testing"\n\nfunc TestBase(t *testing.T){ if Base()!=1 { t.Fatal("base") } }\n' > fixture_test.go
printf '#!/bin/sh\nset -eu\ngo test ./...\n' > scripts/check
chmod 700 scripts/check
printf 'A\n' > docs/input.txt
git add go.mod fixture.go fixture_test.go scripts/check docs/input.txt
git commit -qm B0
base=$(git rev-parse HEAD)
printf '{"version":1,"run_id":"phase-b-fixture","baseline":"%s","protected":["scripts/check"],"dependencies":["go.mod"],"tasks":["controller-marker"]}\n' "$base" > ../plan.json
printf 'fixture=%s\nbaseline=%s\n' "$fixture" "$base"
