package network

type CustomScanSetting struct {
	ScanDepth int      `json:"scanDepth,omitempty"`
	ScanPath  []string `json:"scanPath,omitempty"`
}

type CreateScanTask struct {
	apiVersion string

	TargetIds          []string            `json:"targetIds"`
	Type               int                 `json:"type"`
	Name               string              `json:"name,omitempty"`
	CustomScanSettings []CustomScanSetting `json:"customScanSettings,omitempty"`
}

func (c CreateScanTask) GetApiVersion() string {
	return c.apiVersion
}

func (c *CreateScanTask) SetApiVersion(version string) {
	c.apiVersion = version
}

func (c *CreateScanTask) SetTargetIds(ids []string) {
	c.TargetIds = ids
}

func (c *CreateScanTask) SetType(t int) {
	c.Type = t
}

func (c *CreateScanTask) SetName(name string) {
	c.Name = name
}

func (c *CreateScanTask) AddCustomScanSetting(depth int, paths []string) {
	c.CustomScanSettings = append(c.CustomScanSettings, CustomScanSetting{
		ScanDepth: depth,
		ScanPath:  paths,
	})
}

type CreatedScanTask struct {
	TaskId string `json:"taskId"`
}
