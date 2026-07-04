package network

type SetEndpointLabel struct {
	apiVersion string

	EndpointId string `json:"endpointId"`
	Label      string `json:"label"`
}

func (s *SetEndpointLabel) SetApiVersion(version string) {
	s.apiVersion = version
}

func (s SetEndpointLabel) GetApiVersion() string {
	return s.apiVersion
}
