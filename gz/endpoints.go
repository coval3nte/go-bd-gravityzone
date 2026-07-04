package gz

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/coval3nte/go-bd-gravityzone/helpers"
	"github.com/coval3nte/go-bd-gravityzone/network"
)

type EndpointList []network.Endpoint
type EndpointByGroup map[string]EndpointList

func (e EndpointList) ByGroup() EndpointByGroup {
	endpointsByGroup := make(EndpointByGroup)
	for _, v := range e {
		endpointsByGroup[v.GroupId] = append(endpointsByGroup[v.GroupId], v)
	}
	return endpointsByGroup
}

// FormatText renders the list as a sorted table: name, macs, id, group, ip, os.
// Output is deterministic: sorted by Name then Id.
func (e EndpointList) FormatText() string {
	if len(e) == 0 {
		return ""
	}
	eps := make([]network.Endpoint, len(e))
	copy(eps, e)
	sort.Slice(eps, func(i, j int) bool {
		if eps[i].Name != eps[j].Name {
			return eps[i].Name < eps[j].Name
		}
		return eps[i].Id < eps[j].Id
	})

	var b strings.Builder
	for _, ep := range eps {
		fmt.Fprintf(&b, "%s\t%v\t%s\t%s\t%s\t%s\n",
			ep.Name,
			helpers.StdMacs(append([]string(nil), ep.Macs...)),
			ep.Id,
			ep.GroupId,
			ep.Ip,
			ep.OperatingSystemVersion,
		)
	}
	return b.String()
}

// GetEndpointsPage fetches a single page of endpoints (no recursion).
// page is 1-indexed; perPage is the page size (max 1000).
func (g *GravityZone) GetEndpointsPage(companyId string, page, perPage uint) (EndpointList, error) {
	listComputers := network.NewEndpointsList()
	listComputers.Params.SetCompany(companyId)
	listComputers.Params.SetItemsPerPage(perPage)
	listComputers.Params.SetPage(page)
	listComputers.Params.GetManagedWithBest()

	resp, err := NewRequest(g, network.GetApi(), listComputers, nil)
	if err != nil {
		return EndpointList{}, err
	}

	list, err := network.DecodeEndpointsList(resp)
	if err != nil {
		return EndpointList{}, err
	}

	c := *new(EndpointList)
	for _, v := range list.Result.Items {
		c = append(c, v)
	}
	return c, nil
}

// GetAllEndpoints fetches all endpoints by following HasMoreRecords across pages.
// page is the starting page (1-indexed); perPage is the page size (max 1000).
func (g *GravityZone) GetAllEndpoints(companyId string, page uint, perPage uint) (EndpointList, error) {
	listComputers := network.NewEndpointsList()
	listComputers.Params.SetCompany(companyId)
	listComputers.Params.SetItemsPerPage(perPage)
	listComputers.Params.SetPage(page)
	listComputers.Params.SetAllItems()
	listComputers.Params.GetManagedWithBest()

	resp, err := NewRequest(g, network.GetApi(), listComputers, nil)
	if err != nil {
		return EndpointList{}, err
	}

	list, err := network.DecodeEndpointsList(resp)
	if err != nil {
		return EndpointList{}, err
	}

	c := *new(EndpointList)
	for _, v := range list.Result.Items {
		c = append(c, v)
	}

	if !list.Result.HasMoreRecords {
		return c, nil
	}

	next, err := g.GetAllEndpoints(companyId, page+1, perPage)
	if err != nil {
		return EndpointList{}, err
	}
	return slices.Concat(c, next), nil
}

// EndpointsByGroup returns endpoints indexed by GroupId. Used by the
// groups-reconfigure compound workflow and groups tree printer.
func (g *GravityZone) EndpointsByGroup(companyId string, page, perPage uint) (map[string][]network.Endpoint, error) {
	eps, err := g.GetAllEndpoints(companyId, page, perPage)
	if err != nil {
		return nil, err
	}
	byGroup := EndpointList(eps).ByGroup()
	out := make(map[string][]network.Endpoint, len(byGroup))
	for k, v := range byGroup {
		out[k] = v
	}
	return out, nil
}
