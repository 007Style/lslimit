package main

import "testing"

func TestParseProcLimits(t *testing.T) {
	in := "Limit                     Soft Limit           Hard Limit           Units\nMax cpu time              unlimited            unlimited            seconds\nMax open files            1024                 1048576              files\n"
	s, h, ok := parseProcLimits(in)
	if !ok || s != 1024 || h != 1048576 {
		t.Fatalf("got %d %d %v", s, h, ok)
	}
	if _, _, ok := parseProcLimits("nothing"); ok {
		t.Error("should not parse garbage")
	}
	s, _, _ = parseProcLimits("Max open files            unlimited            unlimited            files\n")
	if s < 1<<40 {
		t.Errorf("unlimited wrong: %d", s)
	}
}

func TestParseLsofCounts(t *testing.T) {
	in := "p100\ncnode\nfcwd\nftxt\nf0\nf1\nf2\nf10\np200\ncsshd\nf0\nf3\n"
	ps := parseLsofCounts(in)
	if len(ps) != 2 || ps[0].Used != 4 || ps[0].Name != "node" || ps[1].Used != 2 {
		t.Fatalf("%+v", ps)
	}
}

func TestParseHandles(t *testing.T) {
	in := "\"Id\",\"ProcessName\",\"Handles\"\r\n\"4\",\"System\",\"2400\"\r\n\"812\",\"chrome\",\"615\"\r\n"
	ps := parseHandles(in)
	if len(ps) != 2 || ps[1].Name != "chrome" || ps[1].Used != 615 {
		t.Fatalf("%+v", ps)
	}
}

func TestPercentMeter(t *testing.T) {
	if p := percent(proc{Used: 128, Limit: 256}); p != 50 {
		t.Errorf("percent %v", p)
	}
	if meter(100) != "██████████" || meter(0) != "░░░░░░░░░░" {
		t.Errorf("meter wrong")
	}
	if limitStr(1<<40) != "unlimited" || limitStr(0) != "?" {
		t.Errorf("limitStr wrong")
	}
}
