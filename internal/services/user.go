package services

import (
	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/yoezasapoetro/pantoupper/pkg/wmi"
)

type UserInfo struct {
	Domain   string `json:"domain"`
	FullName string `json:"full_name"`
	Name     string `json:"name"`
	SID      string `json:"sid"`
}

func getUserInfo(whost *host.WmiHost) ([]*UserInfo, error) {
	queryBuilder := wmi.NewWMIQueryBuilder("Win32_UserAccount").
		AddFilter("Status", "OK").
		AddSelectFields([]string{"Domain", "FullName", "Name", "SID"})

	wmiHandler := wmi.NewWMIHandler(whost).Builder(queryBuilder)

	instances, err := wmiHandler.QueryInstances()
	if err != nil {
		return nil, err
	}
	defer instances.Close()

	var users []*UserInfo

	for _, instance := range instances {
		userInfo := &UserInfo{}
		propertyBuilder := wmi.NewWMIPropertyBuilder(instance, userInfo).
			GetInstanceProperty("Domain").
			GetInstanceProperty("FullName").
			GetInstanceProperty("Name").
			GetInstanceProperty("SID")

		properties, err := propertyBuilder.GetProperties()
		if err != nil {
			return nil, err
		}

		for _, property := range properties {
			switch property.Name {
			case "Domain":
				userInfo.Domain = property.Value.(string)
			case "FullName":
				userInfo.FullName = property.Value.(string)
			case "Name":
				userInfo.Name = property.Value.(string)
			case "SID":
				userInfo.SID = property.Value.(string)
			}
		}

		users = append(users, userInfo)
	}

	return users, nil
}
