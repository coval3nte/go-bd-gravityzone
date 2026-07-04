package network

type GetManagedEndpointDetails struct {
	apiVersion string

	EndpointId string                            `json:"endpointId"`
	Options    *getManagedEndpointDetailsOptions `json:"options,omitempty"`
}

type getManagedEndpointDetailsOptions struct {
	IncludeScanLogs bool `json:"includeScanLogs"`
}

func (g GetManagedEndpointDetails) GetApiVersion() string {
	return g.apiVersion
}

func (g *GetManagedEndpointDetails) SetApiVersion(version string) {
	g.apiVersion = version
}

func (g *GetManagedEndpointDetails) SetEndpointId(id string) {
	g.EndpointId = id
}

func (g *GetManagedEndpointDetails) SetIncludeScanLogs() {
	g.Options = &getManagedEndpointDetailsOptions{
		IncludeScanLogs: true,
	}
}

type ManagedEndpointDetails struct {
	ID                    string        `json:"id"`
	Name                  string        `json:"name"`
	CompanyID             string        `json:"companyId"`
	OperatingSystem       string        `json:"operatingSystem"`
	State                 int           `json:"state"`
	IP                    string        `json:"ip"`
	LastSeen              string        `json:"lastSeen"`
	MachineType           int           `json:"machineType"`
	Agent                 Agent         `json:"agent"`
	Group                 Group         `json:"group"`
	MalwareStatus         MalwareStatus `json:"malwareStatus"`
	Policy                Policy        `json:"policy"`
	Modules               Modules       `json:"modules"`
	Label                 string        `json:"label"`
	MoveState             int           `json:"moveState"`
	ManagedWithBest       bool          `json:"managedWithBest"`
	IsContainerHost       bool          `json:"isContainerHost"`
	ManagedExchangeServer bool          `json:"managedExchangeServer"`
	ManagedRelay          bool          `json:"managedRelay"`
	SecurityServer        bool          `json:"securityServer"`
	RiskScore             struct {
		Value              string `json:"value"`
		Impact             string `json:"impact"`
		Misconfigurations  string `json:"misconfigurations"`
		AppVulnerabilities string `json:"appVulnerabilities"`
		HumanRisks         string `json:"humanRisks"`
	} `json:"riskScore"`
	LastSuccessfulScan struct {
		Name string `json:"name"`
		Date string `json:"date"`
	} `json:"lastSuccessfulScan"`
}

type Policy struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Applied bool   `json:"applied"`
}

type MalwareStatus struct {
	Detection bool `json:"detection"`
	Infected  bool `json:"infected"`
}

type Agent struct {
	EngineVersion           string `json:"engineVersion"`
	PrimaryEngine           int    `json:"primaryEngine"`
	FallbackEngine          int    `json:"fallbackEngine"`
	LastUpdate              string `json:"lastUpdate"`
	Licensed                int    `json:"licensed"`
	ProductOutdated         bool   `json:"productOutdated"`
	ProductUpdateDisabled   bool   `json:"productUpdateDisabled"`
	ProductVersion          string `json:"productVersion"`
	SignatureOutdated       bool   `json:"signatureOutdated"`
	SignatureUpdateDisabled bool   `json:"signatureUpdateDisabled"`
	Type                    int    `json:"type"`
}

type Group struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Modules struct {
	AdvancedThreatControl bool `json:"advancedThreatControl"`
	Antimalware           bool `json:"antimalware"`
	ContentControl        bool `json:"contentControl"`
	DeviceControl         bool `json:"deviceControl"`
	Firewall              bool `json:"firewall"`
	PowerUser             bool `json:"powerUser"`
	Encryption            bool `json:"encryption"`
	EdrSensor             bool `json:"edrSensor"`
	HyperDetect           bool `json:"hyperDetect"`
	PatchManagement       bool `json:"patchManagement"`
	Relay                 bool `json:"relay"`
	SandboxAnalyzer       bool `json:"sandboxAnalyzer"`
	Exchange              bool `json:"exchange"`
	AdvancedAntiExploit   bool `json:"advancedAntiExploit"`
	ContainerProtection   bool `json:"containerProtection"`
	NetworkAttackDefense  bool `json:"networkAttackDefense"`
	IntegrityMonitoring   bool `json:"integrityMonitoring"`
}
