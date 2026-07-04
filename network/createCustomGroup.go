package network

type CreateCustomGroup struct {
	apiVersion string

	GroupName string `json:"groupName"`
	ParentId  string `json:"parentId"`
}

func (c CreateCustomGroup) GetApiVersion() string {
	return c.apiVersion
}

func (c *CreateCustomGroup) SetApiVersion(version string) {
	c.apiVersion = version
}

func (c *CreateCustomGroup) SetGroupName(name string) {
	c.GroupName = name
}

func (c *CreateCustomGroup) SetParent(parentId string) {
	c.ParentId = parentId
}

type CreatedCustomGroup struct {
	Id string `json:"id"`
}
