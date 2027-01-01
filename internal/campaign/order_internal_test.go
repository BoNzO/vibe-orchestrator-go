package campaign

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestLoadRunOrderRealM5File(t *testing.T) {
	f, err := os.Open("../../tests/benchmark/m5/run-order.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	slots, err := LoadRunOrder(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(slots) != 45 || slots[0].Slot != 1 || slots[0].Arm != "A" || slots[44].Slot != 45 || slots[44].Arm != "B" {
		t.Fatalf("unexpected run order: len=%d first=%+v last=%+v", len(slots), slots[0], slots[44])
	}
	arms := map[string]int{}
	for _, slot := range slots {
		arms[slot.Arm]++
	}
	if arms["A"] != 15 || arms["B"] != 15 || arms["C"] != 15 {
		t.Fatalf("arms not balanced: %v", arms)
	}
}

func TestLoadRunOrderR16COnly(t *testing.T) {
	f, err := os.Open("../../tests/benchmark/m5/run-order-r16-c-only.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	slots, err := LoadRunOrder(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(slots) != 2 {
		t.Fatalf("R16 C-only slots = %d, want 2", len(slots))
	}
	for _, slot := range slots {
		if slot.Arm != "C" {
			t.Fatalf("R16 C-only order accepted arm %q: %+v", slot.Arm, slot)
		}
	}
	if slots[0].Slot != 1 || slots[0].Project != "P1" || slots[1].Slot != 2 || slots[1].Project != "P2" {
		t.Fatalf("unexpected R16 C-only order: %+v", slots)
	}
}

func TestLoadRunOrderRejectsMalformedInput(t *testing.T) {
	cases := []string{
		"",
		"slot,block,project,repetition,position,arm\n1,P1-R1,P1,1,1,A\n",
		"slot,block,project,repetition,position,arm,block_order\nx,P1-R1,P1,1,1,A,ABC\n",
		"slot,block,project,repetition,position,arm,block_order\n1,P1-R1,P1,x,1,A,ABC\n",
		"slot,block,project,repetition,position,arm,block_order\n1,P1-R1,P1,1,x,A,ABC\n",
		"slot,block,project,repetition,position,arm,block_order\n1,P1-R1,P1,1,1,A,\n",
		"slot,block,project,repetition,position,arm,block_order\n2,P1-R1,P1,1,1,A,ABC\n",
		"slot,block,project,repetition,position,arm,block_order\n1,P1-R1,P1,1,1,D,ABC\n",
	}
	for _, input := range cases {
		if _, err := LoadRunOrder(strings.NewReader(input)); !errors.Is(err, ErrInvalid) {
			t.Fatalf("malformed order accepted: %q err=%v", input, err)
		}
	}
}

func TestValidateSlotsAndUsageHelpers(t *testing.T) {
	if validateSlots(nil) == nil || validateSlots([]Slot{{Slot: 2}}) == nil {
		t.Fatal("invalid slots accepted")
	}
	good := []Slot{{Slot: 1, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 1, Arm: "A"}}
	if validateSlots(good) != nil {
		t.Fatal("valid slot refused")
	}
	if !terminalStatus(RunCompleted) || terminalStatus(RunRunning) {
		t.Fatal("terminal status mismatch")
	}
	if !validProvenance(ProvenanceMeasured) || validProvenance("other") {
		t.Fatal("provenance mismatch")
	}
	if !validID("run-1") || validID("bad id") || validID("") {
		t.Fatal("ID validation mismatch")
	}
	if !validDigest(strings.Repeat("a", 64)) || validDigest("short") {
		t.Fatal("digest validation mismatch")
	}
	if !finitePositive(1) || finitePositive(0) || finitePositive(-1) || !finiteNonNegative(0) {
		t.Fatal("finite validation mismatch")
	}
	if validSlot(Slot{}) || validSlot(good[0]) != true {
		t.Fatal("slot validation mismatch")
	}
}
