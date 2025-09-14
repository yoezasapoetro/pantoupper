package wmi

import (
	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/microsoft/wmi/pkg/base/instance"
	"github.com/microsoft/wmi/pkg/base/query"
	"github.com/microsoft/wmi/pkg/constant"

	basewmi "github.com/microsoft/wmi/pkg/wmiinstance"
)

type WMIQueryFilters []*query.WmiQueryFilter
type WMIQuerySelectFields []string

type WMIQueryBuilder struct {
	className    string
	filters      WMIQueryFilters
	selectFields WMIQuerySelectFields
	_query       *query.WmiQuery
}

func NewWMIQueryBuilder(className string) *WMIQueryBuilder {
	queryBuilder := &WMIQueryBuilder{
		className:    className,
		selectFields: []string{},
		filters:      []*query.WmiQueryFilter{},
	}

	return queryBuilder
}

func (qb *WMIQueryBuilder) AddFilter(field string, value string) *WMIQueryBuilder {
	qb.filters = append(qb.filters, query.NewWmiQueryFilter(field, value, query.Equals))
	return qb
}

func (qb *WMIQueryBuilder) AddFilterWithComparer(field string, value string, comparer query.CompareOperator) *WMIQueryBuilder {
	qb.filters = append(qb.filters, query.NewWmiQueryFilter(field, value, comparer))
	return qb
}

func (qb *WMIQueryBuilder) AddSelectFields(fields WMIQuerySelectFields) *WMIQueryBuilder {
	qb.selectFields = fields
	return qb
}

func (qb *WMIQueryBuilder) Build() *WMIQueryBuilder {
	if len(qb.selectFields) > 0 {
		qb._query = query.NewWmiQueryWithSelectList(qb.className, qb.selectFields)
	} else {
		qb._query = query.NewWmiQuery(qb.className)
	}

	for _, filter := range qb.filters {
		qb._query.AddFilterWithComparer(filter.Name, filter.Value, filter.Operator)
	}

	return qb
}

func (qb *WMIQueryBuilder) getQuery() *query.WmiQuery {
	qb.Build()

	return qb._query
}

type CustomWMIHandler struct {
	whost   *host.WmiHost
	builder *WMIQueryBuilder
}

func NewWMIHandler(whost *host.WmiHost) *CustomWMIHandler {
	return &CustomWMIHandler{
		whost: whost,
	}
}

func (cwmi *CustomWMIHandler) Builder(builder *WMIQueryBuilder) *CustomWMIHandler {
	cwmi.builder = builder
	return cwmi
}

func (cwmi *CustomWMIHandler) instanceHandler(inquery *query.WmiQuery) (instances basewmi.WmiInstanceCollection, err error) {
	instances, err = instance.GetWmiInstancesFromHost(cwmi.whost, string(constant.CimV2), inquery)
	return
}

func (cwmi *CustomWMIHandler) QueryInstances() (basewmi.WmiInstanceCollection, error) {
	inquery := cwmi.builder.getQuery()

	var instances basewmi.WmiInstanceCollection
	var err error

	if instances, err = cwmi.instanceHandler(inquery); err != nil {
		return nil, err
	}

	return instances, nil
}

func (cwmi *CustomWMIHandler) QuerySingleInstance() (*basewmi.WmiInstance, error) {
	instances, err := cwmi.QueryInstances()
	if err != nil {
		return nil, err
	}

	defer instances.Close()

	if len(instances) == 0 {
		return nil, nil
	}

	return instances[0], nil
}
