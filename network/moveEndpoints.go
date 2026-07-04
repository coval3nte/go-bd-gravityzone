package network

type MoveEndpoints struct {
	apiVersion string

	EndpointIds []string `json:"endpointIds"`
	GroupId     string   `json:"groupId"`
}

func (m MoveEndpoints) GetApiVersion() string {
	return m.apiVersion
}

func (m *MoveEndpoints) SetApiVersion(version string) {
	m.apiVersion = version
}

func (m *MoveEndpoints) SetEndpointIds(ids []string) {
	m.EndpointIds = ids
}

func (m *MoveEndpoints) SetGroupId(id string) {
	m.GroupId = id
}
