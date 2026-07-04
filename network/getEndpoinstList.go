package network

import "errors"

type GetEndpointsList struct {
	apiVersion string

	ParentID  string   `json:"parentId,omitempty"`
	IsManaged bool     `json:"isManaged,omitempty"`
	Page      uint     `json:"page,omitempty"`
	PerPage   uint     `json:"perPage,omitempty"`
	Filters   *filters `json:"filters,omitempty"`
	Options   *options `json:"options,omitempty"`
}

func (g GetEndpointsList) GetApiVersion() string {
	return g.apiVersion
}

func (g *GetEndpointsList) SetApiVersion(version string) {
	g.apiVersion = version
}

func (g *GetEndpointsList) SetCompany(companyId string) {
	g.ParentID = companyId
}

func (g *GetEndpointsList) SetItemsPerPage(i uint) error {
	if i == 0 || i > 1000 {
		return errors.New("invalid items per page")
	}
	g.PerPage = i
	return nil
}

func (g *GetEndpointsList) SetPage(i uint) {
	g.Page = i
}

func (g *GetEndpointsList) SetAllItems() {
	g.doFilters()
	g.Filters.Depth = &depth{AllItemsRecursively: true}
}

func (g *GetEndpointsList) doSecurity() {
	g.doFilters()
	if g.Filters.Security == nil {
		g.Filters.Security = new(security)
	}
}

func (g *GetEndpointsList) doFilters() {
	if g.Filters == nil {
		g.Filters = &filters{}
	}
}

func (g *GetEndpointsList) GetManagedWithBest() {
	g.doSecurity()
	g.Filters.Security.Management.ManagedWithBest = true
}

type filters struct {
	Security *security `json:"security,omitempty"`
	Depth    *depth    `json:"depth,omitempty"`
	Details  *details  `json:"details,omitempty"`
}

type management struct {
	ManagedWithBest        bool `json:"managedWithBest,omitempty"`
	ManagedExchangeServers bool `json:"managedExchangeServers,omitempty"`
	ManagedRelays          bool `json:"managedRelays,omitempty"`
	SecurityServers        bool `json:"securityServers,omitempty"`
}

type depth struct {
	AllItemsRecursively bool `json:"allItemsRecursively"`
}

type security struct {
	Management management `json:"management,omitempty"`
}

type details struct {
	Ssid string   `json:"ssid,omitempty"`
	Macs []string `json:"macs,omitempty"`
	Name string   `json:"name,omitempty"`
}

type options struct {
	ReturnProductOutdated bool `json:"returnProductOutdated,omitempty"`
	IncludeScanLogs       bool `json:"includeScanLogs,omitempty"`
}

type Endpoint struct {
	Id                     string   `json:"id"`
	Name                   string   `json:"name"`
	Label                  string   `json:"label"`
	Fqdn                   string   `json:"fqdn"`
	GroupId                string   `json:"groupId"`
	IsManaged              bool     `json:"isManaged"`
	MachineType            int      `json:"machine"`
	OperatingSystemVersion string   `json:"operatingSystemVersion"`
	Ip                     string   `json:"ip"`
	Macs                   []string `json:"macs"`
	Ssid                   string   `json:"ssid"`
	ManagedWithBest        bool     `json:"managedWithBest"`
	IsContainerHost        bool     `json:"isContainerHost"`
	ManagedExchangeServer  bool     `json:"managedExchangeServer"`
	ManagedRelay           bool     `json:"managedRelay"`
	SecurityServer         bool     `json:"securityServer"`
	Policy                 struct {
		Id      string `json:"id"`
		Name    string `json:"name"`
		Applied bool   `json:"applied"`
	} `json:"policy"`
	ProductOutdated    bool `json:"productOutdated"`
	LastSuccessfulScan struct {
		Name string `json:"name"`
		Date string `json:"date"`
	} `json:"lastSuccessfulScan"`
}

type Pagination struct {
	Page           int  `json:"page"`
	PagesCount     int  `json:"pagesCount"`
	PerPage        int  `json:"perPage"`
	Total          int  `json:"total"`
	HasMoreRecords bool `json:"hasMoreRecords"`
}

type EndpointList struct {
	Pagination
	Items []Endpoint `json:"items"`
}
