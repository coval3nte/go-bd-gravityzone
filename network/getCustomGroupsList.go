package network

type GetCustomGroupsList struct {
	apiVersion string

	ParentId string `json:"parentId,omitempty"`
}

func (g GetCustomGroupsList) GetApiVersion() string {
	return g.apiVersion
}

func (g *GetCustomGroupsList) SetApiVersion(version string) {
	g.apiVersion = version
}

func (g *GetCustomGroupsList) SetParent(c string) {
	g.ParentId = c
}

type CustomGroups struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type CustomGroupsList []CustomGroups
