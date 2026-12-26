-- M5 F2/T09: explicit campaign execution domains. Each logical slot keeps an
-- immutable original physical execution; an infrastructure-invalid original
-- may receive at most one bounded replica with a new execution/root/fixture.
CREATE TABLE IF NOT EXISTS campaign_executions (
  campaign_id TEXT NOT NULL,
  execution_id TEXT NOT NULL,
  logical_slot INTEGER NOT NULL CHECK(logical_slot>=1),
  run_id TEXT NOT NULL,
  kind TEXT NOT NULL CHECK(kind IN ('original','replica')),
  original_execution_id TEXT NOT NULL DEFAULT '',
  root TEXT NOT NULL CHECK(length(root)>1),
  fixture_identity TEXT NOT NULL CHECK(length(fixture_identity)>0),
  candidate_digest TEXT NOT NULL CHECK(length(candidate_digest)=64),
  config_digest TEXT NOT NULL CHECK(length(config_digest)=64),
  project TEXT NOT NULL CHECK(length(project)>0),
  repetition INTEGER NOT NULL CHECK(repetition>=1),
  status TEXT NOT NULL CHECK(status IN ('active','infrastructure_invalid')),
  invalid_evidence_digest TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  PRIMARY KEY(campaign_id, execution_id),
  UNIQUE(campaign_id, run_id),
  UNIQUE(campaign_id, root),
  UNIQUE(campaign_id, fixture_identity),
  FOREIGN KEY(campaign_id, logical_slot) REFERENCES campaign_runs(campaign_id, slot) ON DELETE RESTRICT
);
-- migrate: split
CREATE UNIQUE INDEX IF NOT EXISTS campaign_executions_one_original
ON campaign_executions(campaign_id, logical_slot) WHERE kind='original';
-- migrate: split
CREATE UNIQUE INDEX IF NOT EXISTS campaign_executions_one_replica
ON campaign_executions(campaign_id, original_execution_id) WHERE kind='replica';
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_executions_original_shape
BEFORE INSERT ON campaign_executions
WHEN (NEW.kind='original' AND NEW.original_execution_id!='')
  OR (NEW.kind='replica' AND NEW.original_execution_id='')
BEGIN
  SELECT RAISE(ABORT, 'campaign execution link invalid');
END;
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_executions_immutable_identity
BEFORE UPDATE ON campaign_executions
WHEN OLD.campaign_id!=NEW.campaign_id
  OR OLD.execution_id!=NEW.execution_id
  OR OLD.logical_slot!=NEW.logical_slot
  OR OLD.run_id!=NEW.run_id
  OR OLD.kind!=NEW.kind
  OR OLD.original_execution_id!=NEW.original_execution_id
  OR OLD.root!=NEW.root
  OR OLD.fixture_identity!=NEW.fixture_identity
  OR OLD.candidate_digest!=NEW.candidate_digest
  OR OLD.config_digest!=NEW.config_digest
  OR OLD.project!=NEW.project
  OR OLD.repetition!=NEW.repetition
  OR OLD.created_at!=NEW.created_at
  OR OLD.status!='active'
  OR NEW.status!='infrastructure_invalid'
BEGIN
  SELECT RAISE(ABORT, 'campaign execution immutable');
END;
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_executions_no_delete
BEFORE DELETE ON campaign_executions
BEGIN
  SELECT RAISE(ABORT, 'campaign execution immutable');
END;
-- migrate: split
CREATE TABLE IF NOT EXISTS campaign_replica_proofs (
  campaign_id TEXT NOT NULL,
  replica_execution_id TEXT NOT NULL,
  original_execution_id TEXT NOT NULL,
  no_provider_request_sent INTEGER NOT NULL CHECK(no_provider_request_sent=1),
  no_uncertain_effects INTEGER NOT NULL CHECK(no_uncertain_effects=1),
  no_productive_work INTEGER NOT NULL CHECK(no_productive_work=1),
  no_unknown_cost INTEGER NOT NULL CHECK(no_unknown_cost=1),
  reservation_released INTEGER NOT NULL CHECK(reservation_released=1),
  evidence_digest TEXT NOT NULL CHECK(length(evidence_digest)=64),
  created_at TEXT NOT NULL,
  PRIMARY KEY(campaign_id, replica_execution_id),
  FOREIGN KEY(campaign_id, replica_execution_id) REFERENCES campaign_executions(campaign_id, execution_id) ON DELETE RESTRICT,
  FOREIGN KEY(campaign_id, original_execution_id) REFERENCES campaign_executions(campaign_id, execution_id) ON DELETE RESTRICT
);
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_replica_proofs_no_update
BEFORE UPDATE ON campaign_replica_proofs
BEGIN
  SELECT RAISE(ABORT, 'campaign replica proof immutable');
END;
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_replica_proofs_no_delete
BEFORE DELETE ON campaign_replica_proofs
BEGIN
  SELECT RAISE(ABORT, 'campaign replica proof immutable');
END;
-- migrate: split
CREATE TABLE IF NOT EXISTS campaign_domain_quarantine (
  campaign_id TEXT NOT NULL,
  execution_id TEXT NOT NULL,
  code TEXT NOT NULL,
  status TEXT NOT NULL CHECK(status IN ('open')),
  revision INTEGER NOT NULL DEFAULT 1 CHECK(revision>=1),
  evidence_digest TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  PRIMARY KEY(campaign_id, execution_id),
  FOREIGN KEY(campaign_id, execution_id) REFERENCES campaign_executions(campaign_id, execution_id) ON DELETE RESTRICT
);
-- migrate: split
CREATE TRIGGER IF NOT EXISTS campaign_domain_quarantine_no_delete
BEFORE DELETE ON campaign_domain_quarantine
BEGIN
  SELECT RAISE(ABORT, 'campaign domain quarantine preserved');
END;
