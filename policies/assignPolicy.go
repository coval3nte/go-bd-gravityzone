package policies

type AssignPolicy struct {
	apiVersion string

	TargetIds              []string `json:"targetIds"`
	PolicyId               string   `json:"policyId,omitempty"`
	InheritFromAbove       bool     `json:"inheritFromAbove,omitempty"`
	ForcePolicyInheritance bool     `json:"forcePolicyInheritance,omitempty"`
}

func (a AssignPolicy) GetApiVersion() string {
	return a.apiVersion
}

func (a *AssignPolicy) SetApiVersion(version string) {
	a.apiVersion = version
}

func (a *AssignPolicy) SetTargetIds(ids []string) {
	a.TargetIds = ids
}

func (a *AssignPolicy) SetPolicyId(id string) {
	a.PolicyId = id
}

func (a *AssignPolicy) SetInheritFromAbove() {
	a.InheritFromAbove = true
}

func (a *AssignPolicy) SetForcePolicyInheritance() {
	a.ForcePolicyInheritance = true
}
