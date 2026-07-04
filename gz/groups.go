package gz

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/coval3nte/go-bd-gravityzone/helpers"
	"github.com/coval3nte/go-bd-gravityzone/network"
)

type endpointGroups struct {
	Endpoints *EndpointList
	Group     network.CustomGroups
}

type NetworkHierarchy map[endpointGroups]any

type hierarchyNode struct {
	Group     network.CustomGroups `json:"group"`
	Endpoints []network.Endpoint   `json:"endpoints,omitempty"`
	Children []hierarchyNode      `json:"children,omitempty"`
}

// MarshalJSON emits the hierarchy as a sorted JSON array of hierarchyNode.
// Sorting matches FormatText: groups by Name then Id, endpoints by Name then Id.
func (n NetworkHierarchy) MarshalJSON() ([]byte, error) {
	return json.Marshal(n.nodes())
}

func (n NetworkHierarchy) nodes() []hierarchyNode {
	keys := make([]endpointGroups, 0, len(n))
	for k := range n {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Group.Name != keys[j].Group.Name {
			return keys[i].Group.Name < keys[j].Group.Name
		}
		return keys[i].Group.Id < keys[j].Group.Id
	})

	out := make([]hierarchyNode, 0, len(keys))
	for _, k := range keys {
		v := n[k]
		node := hierarchyNode{Group: k.Group}
		if k.Endpoints != nil {
			eps := make([]network.Endpoint, len(*k.Endpoints))
			copy(eps, *k.Endpoints)
			sort.Slice(eps, func(i, j int) bool {
				if eps[i].Name != eps[j].Name {
					return eps[i].Name < eps[j].Name
				}
				return eps[i].Id < eps[j].Id
			})
			node.Endpoints = eps
		}
		if sub, ok := v.(NetworkHierarchy); ok && sub != nil {
			node.Children = sub.nodes()
		}
		out = append(out, node)
	}
	return out
}

func (n NetworkHierarchy) ApplyEndpoints(endpointsByGroup EndpointByGroup) {
	for k, v := range n {
		if endpoints, ok := endpointsByGroup[k.Group.Id]; ok {
			delete(n, k)
			k.Endpoints = &endpoints
			n[k] = v
		}

		if subHierarchy, ok := v.(NetworkHierarchy); ok {
			subHierarchy.ApplyEndpoints(endpointsByGroup)
		}
	}
}

// FormatText renders the hierarchy as an indented tree. Iteration order is
// deterministic: groups sorted by Name then Id, endpoints by Name then Id.
// Nil sub-hierarchies (leaf groups) are guarded.
func (n NetworkHierarchy) FormatText() string {
	var b strings.Builder
	n.format(&b, 0)
	return b.String()
}

func (n NetworkHierarchy) format(b *strings.Builder, depth uint) {
	indent := strings.Repeat(" ", int(depth))

	keys := make([]endpointGroups, 0, len(n))
	for k := range n {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Group.Name != keys[j].Group.Name {
			return keys[i].Group.Name < keys[j].Group.Name
		}
		return keys[i].Group.Id < keys[j].Group.Id
	})

	for _, k := range keys {
		v := n[k]
		if k.Endpoints != nil {
			eps := make([]network.Endpoint, len(*k.Endpoints))
			copy(eps, *k.Endpoints)
			sort.Slice(eps, func(i, j int) bool {
				if eps[i].Name != eps[j].Name {
					return eps[i].Name < eps[j].Name
				}
				return eps[i].Id < eps[j].Id
			})
			for _, ep := range eps {
				fmt.Fprintf(b, "%s %s %s %#+v %s\n", indent, k.Group.Name, ep.Name, helpers.StdMacs(ep.Macs), ep.Id)
			}
			b.WriteString("\n")
		}

		if sub, ok := v.(NetworkHierarchy); ok && sub != nil {
			sub.format(b, depth+1)
		}
	}
}

func (g *GravityZone) getGroups(rootId string) (network.CustomGroupsList, error) {
	customGroupReq := network.NewCustomGroupsList()
	customGroupReq.Params.SetParent(rootId)
	req, err := NewRequest(g, network.GetApi(), customGroupReq, nil)
	if err != nil {
		return nil, err
	}

	root, err := network.DecodeCustomGroupsList(req)
	if err != nil {
		return nil, err
	}

	return *root.Result, nil
}

func (gravityZone *GravityZone) GetAllGroups(rootId string) (NetworkHierarchy, error) {
	g, err := gravityZone.getGroups(rootId)
	if err != nil {
		return nil, err
	}

	if len(g) == 0 {
		return NetworkHierarchy{}, nil
	}

	subHierarchy := make(NetworkHierarchy)
	for _, v := range g {
		subGroups, err := gravityZone.GetAllGroups(v.Id)
		if err != nil {
			return nil, err
		}

		subHierarchy[endpointGroups{Endpoints: nil, Group: v}] = subGroups
	}

	return subHierarchy, nil
}
