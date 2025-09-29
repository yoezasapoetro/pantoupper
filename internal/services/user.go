package services

import (
	"github.com/microsoft/wmi/pkg/base/host"
	basewmi "github.com/microsoft/wmi/pkg/wmiinstance"
	"github.com/microsoft/wmi/server2019/root/cimv2"
	"github.com/yoezasapoetro/pantoupper/pkg/wmi"
)

type UserInfo struct {
	Domain   string `json:"domain"`
	FullName string `json:"full_name"`
	Name     string `json:"name"`
	SID      string `json:"sid"`
}

type UserAccount struct {
	*cimv2.Win32_UserAccount
}

/*
func userAccountEx1(baseinstance *basewmi.WmiInstance) (*UserAccount, error) {
	wmivm, err := cimv2.NewWin32_UserAccountEx1(baseinstance)
	if err != nil {
		return nil, err
	}

	return &UserAccount{wmivm}, nil
}

func getUserData(whost *host.WmiHost) (UserInfo, error) {
	queryBuilder := wmi.NewWMIQueryBuilder("Win32_UserAccount").
		AddFilter("Status", "OK").
		AddSelectFields("Domain", "FullName", "Name", "SID")

	instances, err := wmi.NewWMIHandler(whost).
		QueryBuilder(queryBuilder).
		QueryInstances()

	if err != nil {
		return UserInfo{}, err
	}
	defer instances.Close()

	var user UserInfo

	for _, instance := range instances {
		inst, err := userAccountEx1(instance)
		if err != nil {
			return UserInfo{}, err
		}

		err = wmi.NewWMIPropertyBuilder(inst, &user).
			GetInstanceProperty("Domain").
			GetInstanceProperty("FullName").
			GetInstanceProperty("Name").
			GetInstanceProperty("SID").
			Extract()

		if err != nil {
			return UserInfo{}, err
		}
	}

	return user, nil
}
*/

func getUserMetric(whost *host.WmiHost) (UserInfo, error) {
	wmiService := wmi.NewWmiComponentBuilder(whost)

	var user UserInfo

	err := wmiService.
		WithQuery("Win32_UserAccount", func(builder *wmi.WmiComponentQueryBuilder) *wmi.WmiComponentQueryBuilder {
			builder.
				WithFilter("Status", "OK").
				WithSelectedFields("Domain", "FullName", "Name", "SID")

			return builder
		}).
		WithComponentInstance(func(instance *basewmi.WmiInstance) (interface{}, error) {
			wmivm, err := cimv2.NewWin32_UserAccountEx1(instance)
			if err != nil {
				return nil, err
			}

			return &UserAccount{wmivm}, nil
		}).
		WithResults(&user).
		Build()

	if err != nil {
		return UserInfo{}, err
	}

	return user, nil
}
