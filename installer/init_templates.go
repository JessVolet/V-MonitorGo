package installer

import (
	"fmt"
	"strings"
)

func renderSystemdService(binPath string) []byte {
	return []byte(strings.ReplaceAll(string(ServiceTemplate), "{{BIN_PATH}}", binPath))
}

func renderOpenRCScript(binPath string) []byte {
	return []byte(fmt.Sprintf(`#!/sbin/openrc-run

name="vmonitor-go"
description="Agente de monitoreo V-MonitorGo"
command="%s"
command_background="yes"
pidfile="/run/${RC_SVCNAME}.pid"

depend() {
	need net
}
`, binPath))
}

func renderRunitScript(binPath string) []byte {
	return []byte(fmt.Sprintf(`#!/bin/sh
exec %s
`, binPath))
}
