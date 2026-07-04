package network

type DeleteEndpoint struct {
	apiVersion string

	EndpointId string `json:"endpointId"`
}

func (d DeleteEndpoint) GetApiVersion() string {
	return d.apiVersion
}

func (d *DeleteEndpoint) SetApiVersion(version string) {
	d.apiVersion = version
}

func (d *DeleteEndpoint) SetEndpointId(id string) {
	d.EndpointId = id
}
