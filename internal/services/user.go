package services

import (
	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/microsoft/wmi/pkg/base/query"
	wmi "github.com/microsoft/wmi/pkg/wmiinstance"
	"github.com/microsoft/wmi/server2019/root/cimv2"
)

type User struct {
	Domain   string
	FullName string
	Name     string
	SID      string
}

func createWinUser() *User {
	return &User{}
}

func (wu *User) SetDomain(domain string) *User {
	wu.Domain = domain

	return wu
}

func (wu *User) SetFullName(fullName string) *User {
	wu.FullName = fullName

	return wu
}

func (wu *User) SetName(name string) *User {
	wu.Name = name

	return wu
}

func (wu *User) SetSID(sid string) *User {
	wu.SID = sid

	return wu
}

type UserAccount struct {
	*cimv2.Win32_UserAccount
}

type UserInfoExtraction struct {
	instance *UserAccount
	errorBag []error
	user     *User
}

func createUserAccount(instance *wmi.WmiInstance) (*UserAccount, error) {
	wmivm, err := cimv2.NewWin32_UserAccountEx1(instance)
	if err != nil {
		return nil, err
	}
	return &UserAccount{wmivm}, nil
}

func makeUserInfoExtraction(
	instance *wmi.WmiInstance,
) *UserInfoExtraction {
	currentInstance, err := createUserAccount(instance)
	_instance := &UserInfoExtraction{
		instance: currentInstance,
		errorBag: make([]error, 0),
		user:     createWinUser(),
	}

	if err != nil {
		_instance.errorBag = append(_instance.errorBag, err)
	}

	return _instance
}

func (uie *UserInfoExtraction) GetUser() *UserInfoExtraction {
	domain, err := uie.instance.GetPropertyDomain()
	if err != nil {
		uie.errorBag = append(uie.errorBag, err)
	} else {
		uie.user.SetDomain(domain)
	}

	fullName, err := uie.instance.GetPropertyFullName()
	if err != nil {
		uie.errorBag = append(uie.errorBag, err)
	} else {
		uie.user.SetFullName(fullName)
	}

	name, err := uie.instance.GetPropertyName()
	if err != nil {
		uie.errorBag = append(uie.errorBag, err)
	} else {
		uie.user.SetName(name)
	}

	sid, err := uie.instance.GetPropertySID()
	if err != nil {
		uie.errorBag = append(uie.errorBag, err)
	} else {
		uie.user.SetSID(sid)
	}

	return uie
}

func (uie *UserInfoExtraction) Extract() (*User, error) {
	for _, err := range uie.errorBag {
		if err != nil {
			return nil, err
		}
	}

	return uie.user, nil
}

func GetUserInfo(whost *host.WmiHost) ([]*User, error) {
	q := query.NewWmiQuery("Win32_UserAccount")
	q.AddFilterWithComparer("Status", "OK", query.Equals)

	winUserInstances, err := instanceHandler(whost, q)
	if err != nil {
		return nil, err
	}

	defer winUserInstances.Close()

	var users []*User

	for _, winUserTmp := range winUserInstances {
		user, err := makeUserInfoExtraction(winUserTmp).
			GetUser().
			Extract()

		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, nil
}
