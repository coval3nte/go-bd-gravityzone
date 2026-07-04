package network

type DeleteCustomGroup struct {
	apiVersion string

	GroupId string `json:"groupId"`
	Force   bool   `json:"force,omitempty"`
}

func (d DeleteCustomGroup) GetApiVersion() string {
	return d.apiVersion
}

func (d *DeleteCustomGroup) SetApiVersion(version string) {
	d.apiVersion = version
}

func (d *DeleteCustomGroup) SetGroupId(id string) {
	d.GroupId = id
}

func (d *DeleteCustomGroup) SetForce() {
	d.Force = true
}
