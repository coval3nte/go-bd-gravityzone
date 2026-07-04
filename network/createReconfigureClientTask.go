package network

import (
	"encoding/json"
	"strings"

	"github.com/coval3nte/go-bd-gravityzone/helpers"
)

type scanModeFields struct {
	Main     int `json:"main"`
	Fallback int `json:"fallback,omitempty"`
}

type scheduler struct {
	Type       int    `json:"type"`
	Recurrence int    `json:"recurrence,omitempty"`
	EveryHour  int    `json:"everyHour,omitempty"`
	StartTime  string `json:"startTime,omitempty"`
	OnWeekDay  int    `json:"onWeekDay,omitempty"`
}

type modules struct {
	AntiMalware           bool `json:"antimalware,omitempty"`
	AdvancedThreatControl bool `json:"advancedThreatControl,omitempty"`
	Firewall              bool `json:"firewall,omitempty"`
	ContentControl        bool `json:"contentControl,omitempty"`
	DeviceControl         bool `json:"deviceControl,omitempty"`
	PowerUser             bool `json:"powerUser,omitempty"`
	Encryption            bool `json:"encryption,omitempty"`
	AdvancedAntiExploit   bool `json:"advancedAntiExploit,omitempty"`
	ContainerProtection   bool `json:"containerProtection,omitempty"`
	EdrSensor             bool `json:"edrSensor,omitempty"`
	PatchManagement       bool `json:"patchManagement,omitempty"`
	NetworkAttackDefense  bool `json:"networkAttackDefense,omitempty"`
	IntegrityMonitoring   bool `json:"integrityMonitoring,omitempty"`
}

func (m modules) MarshalJSON() ([]byte, error) {
	type Alias modules
	return json.Marshal(&struct {
		AntiMalware           int `json:"antimalware,omitempty"`
		AdvancedThreatControl int `json:"advancedThreatControl,omitempty"`
		Firewall              int `json:"firewall,omitempty"`
		ContentControl        int `json:"contentControl,omitempty"`
		DeviceControl         int `json:"deviceControl,omitempty"`
		PowerUser             int `json:"powerUser,omitempty"`
		Encryption            int `json:"encryption,omitempty"`
		AdvancedAntiExploit   int `json:"advancedAntiExploit,omitempty"`
		ContainerProtection   int `json:"containerProtection,omitempty"`
		EdrSensor             int `json:"edrSensor,omitempty"`
		PatchManagement       int `json:"patchManagement,omitempty"`
		NetworkAttackDefense  int `json:"networkAttackDefense,omitempty"`
		IntegrityMonitoring   int `json:"integrityMonitoring,omitempty"`
	}{
		AntiMalware:           helpers.BoolToInt(m.AntiMalware),
		AdvancedThreatControl: helpers.BoolToInt(m.AdvancedThreatControl),
		Firewall:              helpers.BoolToInt(m.Firewall),
		ContentControl:        helpers.BoolToInt(m.ContentControl),
		DeviceControl:         helpers.BoolToInt(m.DeviceControl),
		PowerUser:             helpers.BoolToInt(m.PowerUser),
		Encryption:            helpers.BoolToInt(m.Encryption),
		AdvancedAntiExploit:   helpers.BoolToInt(m.AdvancedAntiExploit),
		ContainerProtection:   helpers.BoolToInt(m.ContainerProtection),
		EdrSensor:             helpers.BoolToInt(m.EdrSensor),
		PatchManagement:       helpers.BoolToInt(m.PatchManagement),
		NetworkAttackDefense:  helpers.BoolToInt(m.NetworkAttackDefense),
		IntegrityMonitoring:   helpers.BoolToInt(m.IntegrityMonitoring),
	})
}

type scanMode struct {
	Type      int             `json:"type,omitempty"`
	Vms       *scanModeFields `json:"vms,omitempty"`
	Computers *scanModeFields `json:"computers,omitempty"`
}

func (s *scanMode) DoVMs() {
	if s.Vms == nil {
		s.Vms = &scanModeFields{}
	}
}

func (s *scanMode) DoComputers() {
	if s.Computers == nil {
		s.Computers = &scanModeFields{}
	}
}

type createReconfigureClientTask struct {
	apiVersion string

	TargetIds []string   `json:"targetIds"`
	Scheduler *scheduler `json:"scheduler,omitempty"`
	Modules   *modules   `json:"modules,omitempty"`
	ScanMode  *scanMode  `json:"scanMode,omitempty"`
}

func (c createReconfigureClientTask) GetApiVersion() string {
	return c.apiVersion
}

func (c *createReconfigureClientTask) SetApiVersion(version string) {
	c.apiVersion = version
}

func (c *createReconfigureClientTask) DoScheduler() {
	if c.Scheduler == nil {
		c.Scheduler = &scheduler{}
	}
}

func (c *createReconfigureClientTask) DoModules() {
	if c.Modules == nil {
		c.Modules = &modules{}
	}
}

func (c *createReconfigureClientTask) DoScanMode() {
	if c.ScanMode == nil {
		c.ScanMode = &scanMode{}
	}
}

// SetModule toggles a named module on or off. Unknown names are ignored.
func (c *createReconfigureClientTask) SetModule(name string, on bool) {
	c.DoModules()
	switch strings.ToLower(name) {
	case "antimalware", "anti_malware":
		c.Modules.AntiMalware = on
	case "advancedthreatcontrol", "advanced_threat_control":
		c.Modules.AdvancedThreatControl = on
	case "firewall":
		c.Modules.Firewall = on
	case "contentcontrol", "content_control":
		c.Modules.ContentControl = on
	case "devicecontrol", "device_control":
		c.Modules.DeviceControl = on
	case "poweruser", "power_user":
		c.Modules.PowerUser = on
	case "encryption":
		c.Modules.Encryption = on
	case "advancedantiexploit", "advanced_anti_exploit":
		c.Modules.AdvancedAntiExploit = on
	case "containerprotection", "container_protection":
		c.Modules.ContainerProtection = on
	case "edrsensor", "edr_sensor":
		c.Modules.EdrSensor = on
	case "patchmanagement", "patch_management":
		c.Modules.PatchManagement = on
	case "networkattackdefense", "network_attack_defense":
		c.Modules.NetworkAttackDefense = on
	case "integritymonitoring", "integrity_monitoring":
		c.Modules.IntegrityMonitoring = on
	}
}

type ReconfigureClientTask []string
