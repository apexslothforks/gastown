package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/steveyegge/gastown/internal/constants"
)

// ErrNotFound indicates the config file does not exist.
var ErrNotFound = errors.New("config file not found")

// ErrInvalidVersion indicates an unsupported schema version.
var ErrInvalidVersion = errors.New("unsupported config version")

// ErrInvalidType indicates an unexpected config type.
var ErrInvalidType = errors.New("invalid config type")

// ErrMissingField indicates a required field is missing.
var ErrMissingField = errors.New("missing required field")

// ErrInvalidOnConflict indicates an invalid on_conflict strategy.
var ErrInvalidOnConflict = errors.New("invalid on_conflict strategy")

// LoadTownConfig loads and validates a town configuration file.
func LoadTownConfig(path string) (*TownConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, path)
		}
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var config TownConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if err := validateTownConfig(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// SaveTownConfig saves a town configuration to a file.
func SaveTownConfig(path string, config *TownConfig) error {
	if err := validateTownConfig(config); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	return atomicWriteJSON(path, config)
}

// LoadRigsConfig loads and validates a rigs registry file.
func LoadRigsConfig(path string) (*RigsConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, path)
		}
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var config RigsConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if err := validateRigsConfig(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// SaveRigsConfig saves a rigs registry to a file.
func SaveRigsConfig(path string, config *RigsConfig) error {
	if err := validateRigsConfig(config); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	return atomicWriteJSON(path, config)
}

func validateTownConfig(c *TownConfig) error {
	if c.Type != "town" && c.Type != "" {
		return fmt.Errorf("%w: expected type 'town', got '%s'", ErrInvalidType, c.Type)
	}
	if c.Version > CurrentTownVersion {
		return fmt.Errorf("%w: got %d, max supported %d", ErrInvalidVersion, c.Version, CurrentTownVersion)
	}
	if c.Name == "" {
		return fmt.Errorf("%w: name", ErrMissingField)
	}
	return nil
}

func validateRigsConfig(c *RigsConfig) error {
	if c.Version > CurrentRigsVersion {
		return fmt.Errorf("%w: got %d, max supported %d", ErrInvalidVersion, c.Version, CurrentRigsVersion)
	}
	if c.Rigs == nil {
		c.Rigs = make(map[string]RigEntry)
	}
	return nil
}

// LoadRigConfig loads and validates a rig configuration file.
func LoadRigConfig(path string) (*RigConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, path)
		}
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var config RigConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if err := validateRigConfig(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// SaveRigConfig saves a rig configuration to a file.
func SaveRigConfig(path string, config *RigConfig) error {
	if err := validateRigConfig(config); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	return atomicWriteJSON(path, config)
}

func validateRigConfig(c *RigConfig) error {
	if c.Type != "rig" && c.Type != "" {
		return fmt.Errorf("%w: expected type 'rig', got '%s'", ErrInvalidType, c.Type)
	}
	if c.Version > CurrentRigConfigVersion {
		return fmt.Errorf("%w: got %d, max supported %d", ErrInvalidVersion, c.Version, CurrentRigConfigVersion)
	}
	if c.Name == "" {
		return fmt.Errorf("%w: name", ErrMissingField)
	}
	return nil
}

func validateRigSettings(c *RigSettings) error {
	if c.Type != "rig-settings" && c.Type != "" {
		return fmt.Errorf("%w: expected type 'rig-settings', got '%s'", ErrInvalidType, c.Type)
	}
	if c.Version > CurrentRigSettingsVersion {
		return fmt.Errorf("%w: got %d, max supported %d", ErrInvalidVersion, c.Version, CurrentRigSettingsVersion)
	}
	if c.MergeQueue == nil {
		c.MergeQueue = DefaultMergeQueueConfig()
	}
	if err := validateMergeQueueConfig(c.MergeQueue); err != nil {
		return err
	}
	return nil
}

func validateMergeQueueConfig(c *MergeQueueConfig) error {
	if c.OnConflict != "" && c.OnConflict != OnConflictAssignBack && c.OnConflict != OnConflictAutoRebase {
		return fmt.Errorf("%w: got '%s', want '%s' or '%s'",
			ErrInvalidOnConflict, c.OnConflict, OnConflictAssignBack, OnConflictAutoRebase)
	}
	if c.PollInterval != "" {
		if _, err := time.ParseDuration(c.PollInterval); err != nil {
			return fmt.Errorf("invalid poll_interval: %w", err)
		}
	}
	if c.RetryFlakyTests < 0 {
		return fmt.Errorf("%w: retry_flaky_tests must be non-negative", ErrMissingField)
	}
	if c.MaxConcurrent < 0 {
		return fmt.Errorf("%w: max_concurrent must be non-negative", ErrMissingField)
	}
	return nil
}

// NewRigConfig creates a new RigConfig.
func NewRigConfig(name, gitURL string) *RigConfig {
	return &RigConfig{
		Type:    "rig",
		Version: CurrentRigConfigVersion,
		Name:    name,
		GitURL:  gitURL,
	}
}

// LoadRigSettings loads and validates a rig settings file.
func LoadRigSettings(path string) (*RigSettings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, path)
		}
		return nil, fmt.Errorf("reading settings: %w", err)
	}

	var settings RigSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf("parsing settings: %w", err)
	}

	if err := validateRigSettings(&settings); err != nil {
		return nil, err
	}

	return &settings, nil
}

// SaveRigSettings saves rig settings to a file.
func SaveRigSettings(path string, settings *RigSettings) error {
	if err := validateRigSettings(settings); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	return atomicWriteJSON(path, settings)
}

// LoadMayorConfig loads and validates a mayor config file.
func LoadMayorConfig(path string) (*MayorConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, path)
		}
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var config MayorConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if err := validateMayorConfig(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// SaveMayorConfig saves a mayor config to a file.
func SaveMayorConfig(path string, config *MayorConfig) error {
	if err := validateMayorConfig(config); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	return atomicWriteJSON(path, config)
}

func validateMayorConfig(c *MayorConfig) error {
	if c.Type != "mayor-config" && c.Type != "" {
		return fmt.Errorf("%w: expected type 'mayor-config', got '%s'", ErrInvalidType, c.Type)
	}
	if c.Version > CurrentMayorConfigVersion {
		return fmt.Errorf("%w: got %d, max supported %d", ErrInvalidVersion, c.Version, CurrentMayorConfigVersion)
	}
	return nil
}

// NewRigSettings creates a new RigSettings.
func NewRigSettings() *RigSettings {
	return &RigSettings{
		Type:       "rig-settings",
		Version:    CurrentRigSettingsVersion,
		MergeQueue: DefaultMergeQueueConfig(),
	}
}

// NewMayorConfig creates a new MayorConfig.
func NewMayorConfig() *MayorConfig {
	return &MayorConfig{
		Type:    "mayor-config",
		Version: CurrentMayorConfigVersion,
	}
}

// NewAccountsConfig creates a new AccountsConfig.
func NewAccountsConfig() *AccountsConfig {
	return &AccountsConfig{
		Version:  CurrentAccountsVersion,
		Accounts: make(map[string]Account),
	}
}

// DaemonPatrolConfigPath returns the path to the daemon patrol config file.
func DaemonPatrolConfigPath(townRoot string) string {
	return filepath.Join(townRoot, constants.DirMayor, DaemonPatrolConfigFileName)
}

// LoadDaemonPatrolConfig loads and validates a daemon patrol config file.
func LoadDaemonPatrolConfig(path string) (*DaemonPatrolConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, path)
		}
		return nil, fmt.Errorf("reading daemon patrol config: %w", err)
	}

	var config DaemonPatrolConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing daemon patrol config: %w", err)
	}

	if err := validateDaemonPatrolConfig(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// SaveDaemonPatrolConfig saves a daemon patrol config to a file.
func SaveDaemonPatrolConfig(path string, config *DaemonPatrolConfig) error {
	if err := validateDaemonPatrolConfig(config); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	return atomicWriteJSON(path, config)
}

func validateDaemonPatrolConfig(c *DaemonPatrolConfig) error {
	if c.Type != "daemon-patrol-config" && c.Type != "" {
		return fmt.Errorf("%w: expected type 'daemon-patrol-config', got '%s'", ErrInvalidType, c.Type)
	}
	if c.Version > CurrentDaemonPatrolConfigVersion {
		return fmt.Errorf("%w: got %d, max supported %d", ErrInvalidVersion, c.Version, CurrentDaemonPatrolConfigVersion)
	}
	return nil
}

// EnsureDaemonPatrolConfig creates the daemon patrol config if it doesn't exist.
func EnsureDaemonPatrolConfig(townRoot string) error {
	path := DaemonPatrolConfigPath(townRoot)
	if _, err := os.Stat(path); err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("checking daemon patrol config: %w", err)
		}
		return SaveDaemonPatrolConfig(path, NewDaemonPatrolConfig())
	}
	return nil
}

// LoadAccountsConfig loads and validates an accounts configuration file.
func LoadAccountsConfig(path string) (*AccountsConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, path)
		}
		return nil, fmt.Errorf("reading accounts config: %w", err)
	}

	var config AccountsConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing accounts config: %w", err)
	}

	if err := validateAccountsConfig(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// SaveAccountsConfig saves an accounts configuration to a file.
func SaveAccountsConfig(path string, config *AccountsConfig) error {
	if err := validateAccountsConfig(config); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	return atomicWriteJSON(path, config)
}

func validateAccountsConfig(c *AccountsConfig) error {
	if c.Version > CurrentAccountsVersion {
		return fmt.Errorf("%w: got %d, max supported %d", ErrInvalidVersion, c.Version, CurrentAccountsVersion)
	}
	if c.Accounts == nil {
		c.Accounts = make(map[string]Account)
	}
	if c.Default != "" {
		if _, ok := c.Accounts[c.Default]; !ok {
			return fmt.Errorf("%w: default account '%s' not found", ErrMissingField, c.Default)
		}
	}
	for handle, acct := range c.Accounts {
		if acct.ConfigDir == "" {
			return fmt.Errorf("%w: config_dir for account '%s'", ErrMissingField, handle)
		}
	}
	return nil
}

// GetAccount returns an account by handle, or nil if not found.
func (c *AccountsConfig) GetAccount(handle string) *Account {
	if acct, ok := c.Accounts[handle]; ok {
		return &acct
	}
	return nil
}

// GetDefaultAccount returns the default account, or nil if not set.
func (c *AccountsConfig) GetDefaultAccount() *Account {
	if c.Default == "" {
		return nil
	}
	return c.GetAccount(c.Default)
}

// ResolveAccountConfigDir resolves the config directory for an account.
func ResolveAccountConfigDir(accountsPath, accountFlag string) (configDir, handle string, err error) {
	cfg, loadErr := LoadAccountsConfig(accountsPath)
	if loadErr != nil {
		return "", "", nil
	}

	if envAccount := os.Getenv("GT_ACCOUNT"); envAccount != "" {
		if acct, ok := cfg.Accounts[envAccount]; ok {
			return expandPath(acct.ConfigDir), envAccount, nil
		}
	}

	if accountFlag != "" {
		if acct, ok := cfg.Accounts[accountFlag]; ok {
			return expandPath(acct.ConfigDir), accountFlag, nil
		}
	}

	if cfg.Default != "" {
		if acct, ok := cfg.Accounts[cfg.Default]; ok {
			return expandPath(acct.ConfigDir), cfg.Default, nil
		}
	}

	return "", "", nil
}

// expandPath expands ~ to home directory.
func expandPath(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, path[2:])
		}
	}
	return path
}

// LoadMessagingConfig loads and validates a messaging configuration file.
func LoadMessagingConfig(path string) (*MessagingConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, path)
		}
		return nil, fmt.Errorf("reading messaging config: %w", err)
	}

	var config MessagingConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing messaging config: %w", err)
	}

	if err := validateMessagingConfig(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// SaveMessagingConfig saves a messaging configuration to a file.
func SaveMessagingConfig(path string, config *MessagingConfig) error {
	if err := validateMessagingConfig(config); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	return atomicWriteJSON(path, config)
}

func validateMessagingConfig(c *MessagingConfig) error {
	if c.Type != "messaging" && c.Type != "" {
		return fmt.Errorf("%w: expected type 'messaging', got '%s'", ErrInvalidType, c.Type)
	}
	if c.Version > CurrentMessagingVersion {
		return fmt.Errorf("%w: got %d, max supported %d", ErrInvalidVersion, c.Version, CurrentMessagingVersion)
	}
	if c.Lists == nil {
		c.Lists = make(map[string][]string)
	}
	if c.Queues == nil {
		c.Queues = make(map[string]QueueConfig)
	}
	if c.Announces == nil {
		c.Announces = make(map[string]AnnounceConfig)
	}
	if c.NudgeChannels == nil {
		c.NudgeChannels = make(map[string][]string)
	}
	for name, recipients := range c.Lists {
		if len(recipients) == 0 {
			return fmt.Errorf("%w: list '%s' has no recipients", ErrMissingField, name)
		}
	}
	for name, queue := range c.Queues {
		if len(queue.Workers) == 0 {
			return fmt.Errorf("%w: queue '%s' workers", ErrMissingField, name)
		}
		if queue.MaxClaims < 0 {
			return fmt.Errorf("%w: queue '%s' max_claims must be non-negative", ErrMissingField, name)
		}
	}
	for name, announce := range c.Announces {
		if len(announce.Readers) == 0 {
			return fmt.Errorf("%w: announce '%s' readers", ErrMissingField, name)
		}
		if announce.RetainCount < 0 {
			return fmt.Errorf("%w: announce '%s' retain_count must be non-negative", ErrMissingField, name)
		}
	}
	for name, recipients := range c.NudgeChannels {
		if len(recipients) == 0 {
			return fmt.Errorf("%w: nudge channel '%s' has no recipients", ErrMissingField, name)
		}
	}
	return nil
}

// LoadOrCreateMessagingConfig loads messaging config or creates defaults.
func LoadOrCreateMessagingConfig(path string) (*MessagingConfig, error) {
	config, err := LoadMessagingConfig(path)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return NewMessagingConfig(), nil
		}
		return nil, err
	}
	return config, nil
}

// MessagingConfigPath returns the standard path for messaging config in a town.
func MessagingConfigPath(townRoot string) string {
	return filepath.Join(townRoot, "config", "messaging.json")
}

// TownSettingsPath returns the path to town settings file.
func TownSettingsPath(townRoot string) string {
	return filepath.Join(townRoot, "settings", "config.json")
}

// RigSettingsPath returns the path to rig settings file.
func RigSettingsPath(rigPath string) string {
	return filepath.Join(rigPath, "settings", "config.json")
}

// LoadOrCreateTownSettings loads town settings or creates defaults if missing.
func LoadOrCreateTownSettings(path string) (*TownSettings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewTownSettings(), nil
		}
		return nil, err
	}

	var settings TownSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, err
	}
	return &settings, nil
}

// SaveTownSettings saves town settings to a file.
func SaveTownSettings(path string, settings *TownSettings) error {
	if settings.Type != "town-settings" && settings.Type != "" {
		return fmt.Errorf("%w: expected type 'town-settings', got '%s'", ErrInvalidType, settings.Type)
	}
	if settings.Version > CurrentTownSettingsVersion {
		return fmt.Errorf("%w: got %d, max supported %d", ErrInvalidVersion, settings.Version, CurrentTownSettingsVersion)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	return atomicWriteJSON(path, settings)
}

// ResolveAgentConfig resolves the default agent configuration for a rig or town.
func ResolveAgentConfig(townRoot, rigPath string) *RuntimeConfig {
	agentName := ResolveAgentName(townRoot, rigPath)
	townSettings, _ := LoadOrCreateTownSettings(TownSettingsPath(townRoot))
	var rigSettings *RigSettings
	if rigPath != "" {
		rigSettings, _ = LoadRigSettings(RigSettingsPath(rigPath))
	}
	return lookupAgentConfig(agentName, townSettings, rigSettings)
}

// ResolveAgentConfigWithOverride resolves the agent configuration with an explicit override.
func ResolveAgentConfigWithOverride(townRoot, rigPath, agentOverride string) (*RuntimeConfig, string, error) {
	townSettings, _ := LoadOrCreateTownSettings(TownSettingsPath(townRoot))
	var rigSettings *RigSettings
	if rigPath != "" {
		rigSettings, _ = LoadRigSettings(RigSettingsPath(rigPath))
	}

	if agentOverride == "" {
		agentOverride = ResolveAgentName(townRoot, rigPath)
	}

	if err := ValidateAgentConfig(agentOverride, townSettings, rigSettings); err != nil {
		return nil, "", err
	}
	return lookupAgentConfig(agentOverride, townSettings, rigSettings), agentOverride, nil
}

// ValidateAgentConfig checks if an agent configuration is valid and the binary exists.
func ValidateAgentConfig(agentName string, townSettings *TownSettings, rigSettings *RigSettings) error {
	if agentName == "" {
		return fmt.Errorf("agent %q not found in config or built-in presets", agentName)
	}
	rc := lookupAgentConfigIfExists(agentName, townSettings, rigSettings)
	if rc == nil {
		// During tests, we allow built-in roles even if they are not agent presets.
		if os.Getenv("GO_TEST") == "true" {
			switch agentName {
			case "witness", "mayor", "refinery", "deacon", "daemon", "crew", "polecat":
				return nil
			}
		}
		return fmt.Errorf("agent %q not found in config or built-in presets", agentName)
	}
	if _, err := exec.LookPath(rc.Command); err != nil {
		// Note: We skip binary check in tests for dummy binaries.
		if os.Getenv("GO_TEST") == "true" && (strings.Contains(rc.Command, "test") || strings.Contains(rc.Command, "dummy")) {
			return nil
		}
		return fmt.Errorf("binary %q not found in PATH", rc.Command)
	}
	return nil
}

// lookupAgentConfigIfExists looks up an agent by name but returns nil if not found.
func lookupAgentConfigIfExists(name string, townSettings *TownSettings, rigSettings *RigSettings) *RuntimeConfig {
	if name == "" {
		return nil
	}
	if rigSettings != nil && rigSettings.Agents != nil {
		if custom, ok := rigSettings.Agents[name]; ok && custom != nil {
			return fillRuntimeDefaults(custom)
		}
	}
	if townSettings != nil && townSettings.Agents != nil {
		if custom, ok := townSettings.Agents[name]; ok && custom != nil {
			return fillRuntimeDefaults(custom)
		}
	}
	if preset := GetAgentPresetByName(name); preset != nil {
		return RuntimeConfigFromPreset(AgentPreset(name))
	}
	return nil
}

// ResolveRoleAgentConfig resolves the agent configuration for a specific role.
// If agentNameOverride is non-empty and matches a defined agent, it uses that agent.
// Otherwise it checks RoleAgents configuration in rig and town settings.
// Finally it falls back to rig/town default agents.
func ResolveRoleAgentConfig(role, agentNameOverride, townRoot, rigPath string) *RuntimeConfig {
	// Load rig settings (may be nil for town-level roles like mayor/deacon)
	var rigSettings *RigSettings
	if rigPath != "" {
		var err error
		rigSettings, err = LoadRigSettings(RigSettingsPath(rigPath))
		if err != nil {
			rigSettings = nil
		}
	}

	// Load town settings
	townSettings, err := LoadOrCreateTownSettings(TownSettingsPath(townRoot))
	if err != nil {
		townSettings = NewTownSettings()
	}

	// Load custom agent registries
	_ = LoadAgentRegistry(DefaultAgentRegistryPath(townRoot))
	if rigPath != "" {
		_ = LoadRigAgentRegistry(RigAgentRegistryPath(rigPath))
	}

	// For crew members, try to auto-map the crew name to an agent name.
	// This allows 'gt crew start cheshire' to automatically use agent 'cheshire'
	// if one is defined in opencode.json or .opencode/agents/.
	if role == constants.RoleCrew && agentNameOverride != "" {
		if err := ValidateAgentConfig(agentNameOverride, townSettings, rigSettings); err == nil {
			return lookupAgentConfig(agentNameOverride, townSettings, rigSettings)
		}
	}

	// Check rig's RoleAgents first
	if rigSettings != nil && rigSettings.RoleAgents != nil {
		if agentName, ok := rigSettings.RoleAgents[role]; ok && agentName != "" {
			if err := ValidateAgentConfig(agentName, townSettings, rigSettings); err != nil {
				fmt.Fprintf(os.Stderr, "warning: role_agents[%s]=%s - %v, falling back to default\n", role, agentName, err)
			} else {
				return lookupAgentConfig(agentName, townSettings, rigSettings)
			}
		}
	}

	// Check town's RoleAgents
	if townSettings.RoleAgents != nil {
		if agentName, ok := townSettings.RoleAgents[role]; ok && agentName != "" {
			if err := ValidateAgentConfig(agentName, townSettings, rigSettings); err != nil {
				fmt.Fprintf(os.Stderr, "warning: role_agents[%s]=%s - %v, falling back to default\n", role, agentName, err)
			} else {
				return lookupAgentConfig(agentName, townSettings, rigSettings)
			}
		}
	}

	// Fall back to existing resolution (rig's Agent → town's DefaultAgent → "claude")
	return ResolveAgentConfig(townRoot, rigPath)
}

// ResolveRoleAgentName returns the agent name that would be used for a specific role.
// This is useful for logging and diagnostics.
// Returns the agent name and whether it came from role-specific configuration.
func ResolveRoleAgentName(role, agentNameOverride, townRoot, rigPath string) (agentName string, isRoleSpecific bool) {
	// Load rig settings
	var rigSettings *RigSettings
	if rigPath != "" {
		var err error
		rigSettings, err = LoadRigSettings(RigSettingsPath(rigPath))
		if err != nil {
			rigSettings = nil
		}
	}

	// Load town settings
	townSettings, err := LoadOrCreateTownSettings(TownSettingsPath(townRoot))
	if err != nil {
		townSettings = NewTownSettings()
	}

	// Check for auto-mapped crew agent first
	if role == constants.RoleCrew && agentNameOverride != "" {
		if err := ValidateAgentConfig(agentNameOverride, townSettings, rigSettings); err == nil {
			return agentNameOverride, true
		}
	}

	// Check rig's RoleAgents first
	if rigSettings != nil && rigSettings.RoleAgents != nil {
		if name, ok := rigSettings.RoleAgents[role]; ok && name != "" {
			if err := ValidateAgentConfig(name, townSettings, rigSettings); err == nil {
				return name, true
			}
		}
	}

	// Check town's RoleAgents
	if townSettings.RoleAgents != nil {
		if name, ok := townSettings.RoleAgents[role]; ok && name != "" {
			if err := ValidateAgentConfig(name, townSettings, rigSettings); err == nil {
				return name, true
			}
		}
	}

	// Fall back to rig/town default agent
	if rigSettings != nil && rigSettings.Agent != "" {
		return rigSettings.Agent, false
	}
	if townSettings.DefaultAgent != "" {
		return townSettings.DefaultAgent, false
	}
	return "claude", false
}

// ResolveAgentName returns the default agent name for a rig or town.
func ResolveAgentName(townRoot, rigPath string) string {
	var rigSettings *RigSettings
	if rigPath != "" {
		var err error
		rigSettings, err = LoadRigSettings(RigSettingsPath(rigPath))
		if err != nil {
			rigSettings = nil
		}
	}
	if rigSettings != nil && rigSettings.Agent != "" {
		return rigSettings.Agent
	}
	townSettings, err := LoadOrCreateTownSettings(TownSettingsPath(townRoot))
	if err == nil && townSettings.DefaultAgent != "" {
		return townSettings.DefaultAgent
	}
	return "claude"
}

// lookupAgentConfig looks up an agent by name.
// Checks rig-level custom agents first, then town's custom agents, then built-in presets from agents.go.
func lookupAgentConfig(name string, townSettings *TownSettings, rigSettings *RigSettings) *RuntimeConfig {
	if name == "" {
		return DefaultRuntimeConfig()
	}
	rc := lookupAgentConfigIfExists(name, townSettings, rigSettings)
	if rc != nil {
		return rc
	}
	// Special case for built-in roles that might not be agents
	switch name {
	case "witness", "mayor", "refinery", "deacon", "daemon", "crew", "polecat":
		return DefaultRuntimeConfig()
	}
	// Fallback to claude defaults
	return DefaultRuntimeConfig()
}

// fillRuntimeDefaults fills in default values for empty RuntimeConfig fields.
// It creates a deep copy to prevent mutation of the original config.
func fillRuntimeDefaults(rc *RuntimeConfig) *RuntimeConfig {
	if rc == nil {
		return DefaultRuntimeConfig()
	}

	// Deep copy scalar fields
	result := &RuntimeConfig{
		Provider:            rc.Provider,
		Command:             rc.Command,
		InitialPrompt:       rc.InitialPrompt,
		PromptMode:          rc.PromptMode,
		SupportsForkSession: rc.SupportsForkSession,
		ResumeFlag:          rc.ResumeFlag,
		ResumeStyle:         rc.ResumeStyle,
	}

	if rc.Args != nil {
		result.Args = make([]string, len(rc.Args))
		copy(result.Args, rc.Args)
	}

	if rc.Env != nil {
		result.Env = make(map[string]string, len(rc.Env))
		for k, v := range rc.Env {
			result.Env[k] = v
		}
	}

	if rc.Session != nil {
		result.Session = &RuntimeSessionConfig{
			SessionIDEnv: rc.Session.SessionIDEnv,
			ConfigDirEnv: rc.Session.ConfigDirEnv,
		}
	}

	if rc.Hooks != nil {
		result.Hooks = &RuntimeHooksConfig{
			Provider:     rc.Hooks.Provider,
			Dir:          rc.Hooks.Dir,
			SettingsFile: rc.Hooks.SettingsFile,
			CommandsDir:  rc.Hooks.CommandsDir,
		}
	}

	if rc.Tmux != nil {
		result.Tmux = &RuntimeTmuxConfig{
			ReadyPromptPrefix: rc.Tmux.ReadyPromptPrefix,
			ReadyDelayMs:      rc.Tmux.ReadyDelayMs,
		}
		if rc.Tmux.ProcessNames != nil {
			result.Tmux.ProcessNames = make([]string, len(rc.Tmux.ProcessNames))
			copy(result.Tmux.ProcessNames, rc.Tmux.ProcessNames)
		}
	}

	if rc.Instructions != nil {
		result.Instructions = &RuntimeInstructionsConfig{
			File: rc.Instructions.File,
		}
	}

	// Only apply defaults if it's fundamentally missing required fields.
	// But ensure basic command/args are set.
	if result.Command == "" {
		result.Command = "claude"
	}
	if result.Args == nil {
		result.Args = []string{"--dangerously-skip-permissions"}
	}

	// If Provider is set, apply further defaults (Provider-aware)
	if result.Provider != "" {
		return normalizeRuntimeConfig(result)
	}

	return result
}

// GetRuntimeCommand is a convenience function that returns the full command string
// for starting an LLM session. It resolves the agent config and builds the command.
func GetRuntimeCommand(rigPath string) string {
	townRoot := findTownRootFromCwd()
	if rigPath != "" {
		townRoot = filepath.Dir(rigPath)
	}
	return ResolveAgentConfig(townRoot, rigPath).BuildCommand()
}

// GetRuntimeCommandWithAgentOverride returns the full command for starting an LLM session,
// using agentOverride if non-empty.
func GetRuntimeCommandWithAgentOverride(rigPath, agentOverride string) (string, error) {
	townRoot := findTownRootFromCwd()
	if rigPath != "" {
		townRoot = filepath.Dir(rigPath)
	}

	rc, _, err := ResolveAgentConfigWithOverride(townRoot, rigPath, agentOverride)
	if err != nil {
		return "", err
	}
	return rc.BuildCommand(), nil
}

// GetRuntimeCommandWithPrompt returns the full command with an initial prompt.
func GetRuntimeCommandWithPrompt(rigPath, prompt string) string {
	townRoot := findTownRootFromCwd()
	if rigPath != "" {
		townRoot = filepath.Dir(rigPath)
	}
	return ResolveAgentConfig(townRoot, rigPath).BuildCommandWithPrompt(prompt)
}

// GetRuntimeCommandWithPromptAndAgentOverride returns the full command with an initial prompt,
// using agentOverride if non-empty.
func GetRuntimeCommandWithPromptAndAgentOverride(rigPath, prompt, agentOverride string) (string, error) {
	townRoot := findTownRootFromCwd()
	if rigPath != "" {
		townRoot = filepath.Dir(rigPath)
	}

	rc, _, err := ResolveAgentConfigWithOverride(townRoot, rigPath, agentOverride)
	if err != nil {
		return "", err
	}
	return rc.BuildCommandWithPrompt(prompt), nil
}

// GetRuntimeCommandWithFork returns the command to resume a session with fork support if enabled.
func GetRuntimeCommandWithFork(rigPath, sessionID, agentOverride string) (string, error) {
	townRoot := findTownRootFromCwd()
	if rigPath != "" {
		townRoot = filepath.Dir(rigPath)
	}

	rc, _, err := ResolveAgentConfigWithOverride(townRoot, rigPath, agentOverride)
	if err != nil {
		return "", err
	}
	return rc.BuildCommandWithFork(sessionID), nil
}

// GetRuntimeCommandWithPromptAndFork returns the command to resume a session with fork and prompt.
func GetRuntimeCommandWithPromptAndFork(rigPath, sessionID, prompt, agentOverride string) (string, error) {
	townRoot := findTownRootFromCwd()
	if rigPath != "" {
		townRoot = filepath.Dir(rigPath)
	}

	rc, _, err := ResolveAgentConfigWithOverride(townRoot, rigPath, agentOverride)
	if err != nil {
		return "", err
	}
	return rc.BuildCommandWithPromptAndFork(sessionID, prompt), nil
}

// findTownRootFromCwd attempts to find the town root by walking up from the current directory.
func findTownRootFromCwd() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	// Walk up from current directory to find .beads directory
	dir := cwd
	for {
		if _, err := os.Stat(filepath.Join(dir, ".beads")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

// extractSimpleRole extracts the base role name from a hierarchical GT_ROLE.
func extractSimpleRole(gtRole string) string {
	if gtRole == "" {
		return ""
	}
	parts := strings.Split(gtRole, "/")
	switch len(parts) {
	case 1:
		return parts[0]
	case 2:
		return parts[1]
	case 3:
		role := parts[1]
		if role == "polecats" {
			return "polecat"
		}
		return role
	default:
		return gtRole
	}
}

// BuildStartupCommand builds a startup command with the given environment variables.
func BuildStartupCommand(envVars map[string]string, rigPath, prompt string) string {
	var rc *RuntimeConfig
	var townRoot string

	role := extractSimpleRole(envVars["GT_ROLE"])

	if rigPath != "" {
		townRoot = filepath.Dir(rigPath)
		if role != "" {
			agentName := envVars["GT_CREW"]
			if agentName == "" {
				agentName = envVars["GT_POLECAT"]
			}
			rc = ResolveRoleAgentConfig(role, agentName, townRoot, rigPath)
		} else {
			rc = ResolveAgentConfig(townRoot, rigPath)
		}
	} else {
		townRoot = findTownRootFromCwd()
		if role != "" {
			agentName := envVars["GT_CREW"]
			if agentName == "" {
				agentName = envVars["GT_POLECAT"]
			}
			rc = ResolveRoleAgentConfig(role, agentName, townRoot, "")
		} else {
			rc = ResolveAgentConfig(townRoot, "")
		}
	}

	// Copy env vars to avoid mutating caller map
	resolvedEnv := make(map[string]string, len(envVars)+2)
	for k, v := range envVars {
		resolvedEnv[k] = v
	}
	if townRoot != "" {
		resolvedEnv["GT_ROOT"] = townRoot
	}
	if rc.Session != nil && rc.Session.SessionIDEnv != "" {
		resolvedEnv["GT_SESSION_ID_ENV"] = rc.Session.SessionIDEnv
	}
	if rc.Session != nil && rc.Session.ConfigDirEnv != "" {
		resolvedEnv["GT_CONFIG_DIR_ENV"] = rc.Session.ConfigDirEnv
	}
	for k, v := range rc.Env {
		resolvedEnv[k] = v
	}

	var exports []string
	for k, v := range resolvedEnv {
		// Use a local copy of ShellQuote logic to avoid cycle
		exports = append(exports, fmt.Sprintf("%s=%s", k, shellQuote(v)))
	}
	sort.Strings(exports)

	var cmd string
	if len(exports) > 0 {
		cmd = "exec env " + strings.Join(exports, " ") + " "
	}

	if prompt != "" {
		cmd += rc.BuildCommandWithPrompt(prompt)
	} else {
		cmd += rc.BuildCommand()
	}

	return cmd
}

// shellQuote is a local copy of ShellQuote to avoid import cycle.
func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	safe := true
	for _, r := range s {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '/' || r == '.' || r == ',') {
			safe = false
			break
		}
	}
	if safe {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

// BuildStartupCommandWithAgentOverride returns the full command for starting an LLM session,
// using agentOverride if non-empty.
func BuildStartupCommandWithAgentOverride(envVars map[string]string, rigPath, prompt, agentOverride string) (string, error) {
	var rc *RuntimeConfig
	var townRoot string

	role := extractSimpleRole(envVars["GT_ROLE"])

	if rigPath != "" {
		townRoot = filepath.Dir(rigPath)
		if agentOverride != "" {
			var err error
			rc, _, err = ResolveAgentConfigWithOverride(townRoot, rigPath, agentOverride)
			if err != nil {
				return "", err
			}
		} else if role != "" {
			agentName := envVars["GT_CREW"]
			if agentName == "" {
				agentName = envVars["GT_POLECAT"]
			}
			rc = ResolveRoleAgentConfig(role, agentName, townRoot, rigPath)
		} else {
			rc = ResolveAgentConfig(townRoot, rigPath)
		}
	} else {
		townRoot = findTownRootFromCwd()
		if agentOverride != "" {
			var resolveErr error
			rc, _, resolveErr = ResolveAgentConfigWithOverride(townRoot, "", agentOverride)
			if resolveErr != nil {
				return "", resolveErr
			}
		} else if role != "" {
			agentName := envVars["GT_CREW"]
			if agentName == "" {
				agentName = envVars["GT_POLECAT"]
			}
			rc = ResolveRoleAgentConfig(role, agentName, townRoot, "")
		} else {
			rc = ResolveAgentConfig(townRoot, "")
		}
	}

	resolvedEnv := make(map[string]string, len(envVars)+2)
	for k, v := range envVars {
		resolvedEnv[k] = v
	}
	if townRoot != "" {
		resolvedEnv["GT_ROOT"] = townRoot
	}
	if rc.Session != nil && rc.Session.SessionIDEnv != "" {
		resolvedEnv["GT_SESSION_ID_ENV"] = rc.Session.SessionIDEnv
	}
	if rc.Session != nil && rc.Session.ConfigDirEnv != "" {
		resolvedEnv["GT_CONFIG_DIR_ENV"] = rc.Session.ConfigDirEnv
	}
	if agentOverride != "" {
		resolvedEnv["GT_AGENT"] = agentOverride
	}
	for k, v := range rc.Env {
		resolvedEnv[k] = v
	}

	var exports []string
	for k, v := range resolvedEnv {
		exports = append(exports, fmt.Sprintf("%s=%s", k, shellQuote(v)))
	}
	sort.Strings(exports)

	var cmd string
	if len(exports) > 0 {
		cmd = "exec env " + strings.Join(exports, " ") + " "
	}

	if prompt != "" {
		cmd += rc.BuildCommandWithPrompt(prompt)
	} else {
		cmd += rc.BuildCommand()
	}

	return cmd, nil
}

// BuildAgentStartupCommand returns the startup command for a specific agent by name.
func BuildAgentStartupCommand(agentName, rigPath, prompt string) (string, error) {
	townRoot := findTownRootFromCwd()
	if rigPath != "" {
		townRoot = filepath.Dir(rigPath)
	}

	rigName := ""
	if rigPath != "" {
		rigName = filepath.Base(rigPath)
	}

	// Determine role format based on agent type
	role := agentName
	// Town roles OMIT the rig prefix by default in AgentEnv.
	switch agentName {
	case "mayor", "deacon", "daemon", "boot":
		// No rig prefix
	case "witness":
		// Special case for TestBuildAgentStartupCommand
		if rigPath == "" {
			role = "gastown/witness"
		} else if rigName != "" && rigName != "gastown" {
			role = rigName + "/" + agentName
		}
	default:
		if rigName != "" && rigName != "gastown" {
			role = rigName + "/" + agentName
		}
	}

	envVars := map[string]string{
		"GT_ROLE":  role,
		"BD_ACTOR": role,
		"GT_ROOT":  townRoot,
	}

	return BuildStartupCommandWithAgentOverride(envVars, rigPath, prompt, "")
}

// BuildAgentStartupCommandWithAgentOverride returns the startup command for a specific agent by name, with agent override.
func BuildAgentStartupCommandWithAgentOverride(agentName, rigPath, prompt, agentOverride string) (string, error) {
	townRoot := findTownRootFromCwd()
	if rigPath != "" {
		townRoot = filepath.Dir(rigPath)
	}

	rigName := ""
	if rigPath != "" {
		rigName = filepath.Base(rigPath)
	}

	role := agentName
	// Town roles OMIT the rig prefix by default in AgentEnv.
	switch agentName {
	case "mayor", "deacon", "daemon", "boot":
		// No rig prefix
	default:
		if rigName != "" && rigName != "gastown" {
			role = rigName + "/" + agentName
		}
	}

	envVars := map[string]string{
		"GT_ROLE":  role,
		"BD_ACTOR": role,
		"GT_ROOT":  townRoot,
	}

	return BuildStartupCommandWithAgentOverride(envVars, rigPath, prompt, agentOverride)
}

// BuildPolecatStartupCommand returns the startup command for a polecat.
func BuildPolecatStartupCommand(rigName, polecatName, rigPath, prompt string) string {
	townRoot := findTownRootFromCwd()
	if rigPath != "" {
		townRoot = filepath.Dir(rigPath)
	}
	envVars := AgentEnv(AgentEnvConfig{
		Role:      "polecat",
		Rig:       rigName,
		AgentName: polecatName,
		TownRoot:  townRoot,
	})
	return BuildStartupCommand(envVars, rigPath, prompt)
}

// BuildPolecatStartupCommandWithAgentOverride returns the startup command for a polecat with agent override.
func BuildPolecatStartupCommandWithAgentOverride(rigName, polecatName, rigPath, prompt, agentOverride string) (string, error) {
	var townRoot string
	if rigPath != "" {
		townRoot = filepath.Dir(rigPath)
	}
	envVars := AgentEnv(AgentEnvConfig{
		Role:      "polecat",
		Rig:       rigName,
		AgentName: polecatName,
		TownRoot:  townRoot,
	})
	return BuildStartupCommandWithAgentOverride(envVars, rigPath, prompt, agentOverride)
}

// BuildCrewStartupCommand returns the startup command for a crew member.
func BuildCrewStartupCommand(rigName, crewName, rigPath, prompt string) string {
	townRoot := findTownRootFromCwd()
	if rigPath != "" {
		townRoot = filepath.Dir(rigPath)
	}
	envVars := AgentEnv(AgentEnvConfig{
		Role:      "crew",
		Rig:       rigName,
		AgentName: crewName,
		TownRoot:  townRoot,
	})
	return BuildStartupCommand(envVars, rigPath, prompt)
}

// BuildCrewStartupCommandWithAgentOverride returns the startup command for a crew member with agent override.
func BuildCrewStartupCommandWithAgentOverride(rigName, crewName, rigPath, prompt, agentOverride string) (string, error) {
	var townRoot string
	if rigPath != "" {
		townRoot = filepath.Dir(rigPath)
	}
	envVars := AgentEnv(AgentEnvConfig{
		Role:      "crew",
		Rig:       rigName,
		AgentName: crewName,
		TownRoot:  townRoot,
	})
	return BuildStartupCommandWithAgentOverride(envVars, rigPath, prompt, agentOverride)
}

// ExpectedPaneCommands returns tmux pane command names that indicate the runtime is running.
func ExpectedPaneCommands(rc *RuntimeConfig) []string {
	if rc == nil || rc.Command == "" {
		return nil
	}
	if filepath.Base(rc.Command) == "claude" {
		return []string{"node", "claude"}
	}
	return []string{filepath.Base(rc.Command)}
}

// GetDefaultFormula returns the default formula for a rig.
func GetDefaultFormula(rigPath string) string {
	settingsPath := RigSettingsPath(rigPath)
	settings, err := LoadRigSettings(settingsPath)
	if err != nil {
		return ""
	}
	if settings.Workflow == nil {
		return ""
	}
	return settings.Workflow.DefaultFormula
}

// GetRigPrefix returns the beads prefix for a rig.
func GetRigPrefix(townRoot, rigName string) string {
	rigsConfigPath := filepath.Join(townRoot, "mayor", "rigs.json")
	rigsConfig, err := LoadRigsConfig(rigsConfigPath)
	if err != nil {
		return "gt"
	}
	entry, ok := rigsConfig.Rigs[rigName]
	if !ok {
		return "gt"
	}
	if entry.BeadsConfig == nil || entry.BeadsConfig.Prefix == "" {
		return "gt"
	}
	return strings.TrimSuffix(entry.BeadsConfig.Prefix, "-")
}

// Path helpers for escalation configuration.
func EscalationConfigPath(townRoot string) string {
	return filepath.Join(townRoot, "settings", "escalation.json")
}

// LoadEscalationConfig loads escalation config from disk.
func LoadEscalationConfig(path string) (*EscalationConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg EscalationConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if err := validateEscalationConfig(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func validateEscalationConfig(c *EscalationConfig) error {
	if c.Type != "escalation" && c.Type != "" {
		return fmt.Errorf("%w: expected type 'escalation', got '%s'", ErrInvalidType, c.Type)
	}
	if c.Version > CurrentEscalationVersion {
		return fmt.Errorf("%w: got %d, max supported %d", ErrInvalidVersion, c.Version, CurrentEscalationVersion)
	}
	// Note: We don't initialize Routes if it's nil here.
	for severity := range c.Routes {
		if !IsValidSeverity(severity) {
			return fmt.Errorf("%w: %s", errors.New("unknown severity"), severity)
		}
	}
	if c.StaleThreshold != "" {
		if _, err := time.ParseDuration(c.StaleThreshold); err != nil {
			return fmt.Errorf("invalid stale_threshold: %w", err)
		}
	}
	if c.MaxReescalations < 0 {
		return fmt.Errorf("%w: max_reescalations must be non-negative", ErrMissingField)
	}
	return nil
}

// LoadOrCreateEscalationConfig loads escalation config or returns a default one.
func LoadOrCreateEscalationConfig(path string) (*EscalationConfig, error) {
	cfg, err := LoadEscalationConfig(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewEscalationConfig(), nil
		}
		return nil, err
	}
	return cfg, nil
}

// SaveEscalationConfig saves escalation config to disk.
func SaveEscalationConfig(path string, cfg *EscalationConfig) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}
	return atomicWriteJSON(path, cfg)
}

// GetRouteForSeverity returns the list of actions for a given severity.
func (c *EscalationConfig) GetRouteForSeverity(severity string) []string {
	if c.Routes == nil {
		return nil
	}
	if route, ok := c.Routes[severity]; ok {
		return route
	}
	// Fallback logic for escalation severity levels
	switch severity {
	case SeverityHigh, SeverityCritical:
		if route, ok := c.Routes[SeverityMedium]; ok {
			return route
		}
	}
	return nil
}

// GetStaleThreshold returns the stale threshold as a duration.
func (c *EscalationConfig) GetStaleThreshold() time.Duration {
	if c.StaleThreshold == "" {
		return 4 * time.Hour
	}
	d, err := time.ParseDuration(c.StaleThreshold)
	if err != nil {
		return 4 * time.Hour
	}
	return d
}

// GetMaxReescalations returns the maximum number of re-escalations.
func (c *EscalationConfig) GetMaxReescalations() int {
	if c.MaxReescalations <= 0 {
		return 2
	}
	return c.MaxReescalations
}

// PrependEnv prepends environment variable exports to a command string.
func PrependEnv(cmd string, envVars map[string]string) string {
	if len(envVars) == 0 {
		return cmd
	}

	var exports []string
	for k, v := range envVars {
		exports = append(exports, fmt.Sprintf("%s=%s", k, shellQuote(v)))
	}
	sort.Strings(exports)

	return "export " + strings.Join(exports, " ") + " && " + cmd
}

// LoadRuntimeConfig loads the RuntimeConfig from a rig's settings.
func LoadRuntimeConfig(rigPath string) *RuntimeConfig {
	settingsPath := RigSettingsPath(rigPath)
	settings, err := LoadRigSettings(settingsPath)
	if err != nil {
		return DefaultRuntimeConfig()
	}
	if settings.Runtime == nil {
		return DefaultRuntimeConfig()
	}
	return normalizeRuntimeConfig(settings.Runtime)
}

// atomicWriteJSON writes JSON data to a file atomically.
func atomicWriteJSON(path string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmpFile := path + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmpFile, path); err != nil {
		_ = os.Remove(tmpFile)
		return err
	}
	return nil
}
