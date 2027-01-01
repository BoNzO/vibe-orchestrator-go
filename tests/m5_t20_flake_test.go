package contract_test

import (
	"os/exec"
	"testing"
)

func TestT20BaselineFlakePolicy(t *testing.T) {
	code := `
import sys
sys.path.insert(0,"../scripts/m5")
from t20_flake import classify, compare
import hashlib
h=lambda s:hashlib.sha256(s.encode()).hexdigest()
def sample(side,i,outcome):
 return dict(side=side,round=i,source=h(side),environment=h("E"),test_digest=h("test"),test="TestClock",outcome=outcome,signature=h("clock") if outcome=="fail" else "",evidence=h(side+str(i)))
def decide(a,b,c,d,**kw):
 kw.setdefault("outside_scope",False)
 rows=[sample(side,i,o) for (side,i),o in zip([("baseline",1),("candidate",1),("baseline",2),("candidate",2)],(a,b,c,d))]
 return classify(rows,**kw)["classification"]
p,f="pass","fail"
assert decide(p,f,p,f)=="REWORK"
assert decide(p,f,p,f,regression_proven=True)=="FAIL"
assert decide(p,f,p,f,outside_scope=True)=="BLOCKED"
assert decide(f,f,p,p,outside_scope=True)=="BLOCKED"
assert decide(f,f,p,p,outside_scope=True,independence_proven=True)=="BASELINE_FLAKY_CONFIRMED"
assert decide(f,f,f,f,outside_scope=True,independence_proven=True)=="BASELINE_DEFECT"
assert decide(p,p,p,p)=="BLOCKED"
rows=[]
def capture(side,i):
 row=sample(side,i,f if i==1 else p)
 rows.append(row)
 return row
result=compare(capture,outside_scope=True,independence_proven=True)
assert len(rows)==4 and result["gate"]=="BLOCKED" and result["observations"]==rows
assert result["classification"]=="BASELINE_FLAKY_CONFIRMED"
for bad in (rows[:3],rows+rows[:2],rows[::-1],[],None):
 assert classify(bad)["classification"]=="BLOCKED"
for key,val in (("round",True),("test_digest",h("other")),("environment",h("other")),("signature",h("other")),("evidence",rows[0]["evidence"]),("outcome","timeout"),("source",h("baseline")),("test","Other")):
 bad=[dict(x) for x in rows]
 bad[1][key]=val
 assert classify(bad,outside_scope=True,independence_proven=True)["classification"]=="BLOCKED"
assert classify(rows,outside_scope=True,independence_proven="true")["classification"]=="BLOCKED"
`
	if out, err := exec.Command("python3", "-B", "-c", code).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
