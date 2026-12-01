// SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
// SPDX-License-Identifier: GPL-3.0-or-later

package cli

import "github.com/James-HoneyBadger/honey-ledger/pkg/settings"

// CliUsingConfig represents a cli that need to use config
type CliUsingConfig struct {
	container *settings.ConfigContainer
}

// CurrentConfig returns the current config
func (l *CliUsingConfig) CurrentConfig() *settings.Config {
	return l.container.GetCurrentConfig()
}
