package main

import (
	"context"
	"strconv"
	"strings"
)

func inspectFirewall(ctx context.Context, d *lanChecks, s overlayState) {
	// Query enabled inbound allow rules without elevation. Profiles and program
	// restrictions still apply, so only report explicit rule matches.
	out, err := shellDialog(ctx, `$ErrorActionPreference='Stop'; Get-NetFirewallRule -PolicyStore ActiveStore -Direction Inbound -Enabled True -Action Allow | Get-NetFirewallPortFilter | ForEach-Object {foreach($p in $_.LocalPort){ "$($_.Protocol)/$p" }}; 'done'`)
	if err != nil || !strings.HasSuffix(strings.TrimSpace(out), "done") {
		return
	}
	rules := "\n" + strings.ReplaceAll(out, "\r", "") + "\n"
	d.UDP = explicitRule(strings.Contains(rules, "\nUDP/"+strconv.Itoa(s.Port)+"\n"))
	d.TCP = explicitRule(strings.Contains(rules, "\nTCP/"+port+"\n"))
}
