package main

import "testing"

func TestNixFirewallRules(t *testing.T) {
	rules := "ip46tables -A nixos-fw -p tcp --dport 47831 -j nixos-fw-accept -i woz+\nip46tables -A nixos-fw -p udp --dport 11010 -j nixos-fw-accept \n"
	if u, v := nixRules(rules, "11010", "wozabcdef"); u != "rule" || v != "rule" {
		t.Fatal(u, v)
	}
	if u, v := nixRules(rules, "11011", "eth0"); u != "missing" || v != "missing" {
		t.Fatal(u, v)
	}
	if u, v := nixRules("", "11010", "wozabcdef"); u != "" || v != "" {
		t.Fatal("unknown ruleset should stay unknown")
	}
}
