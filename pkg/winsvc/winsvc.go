package winsvc

// import (
// 	"golang.org/x/sys/windows/svc"
// )

type windowsService struct {
	name        string
	description string
}

func newDaemon() {

}

func (win *windowsService) Install() (string, error) {
	return "", nil
}

func (win *windowsService) Remove() error {
	return nil
}

func (win *windowsService) Start() error {
	return nil
}

func (win *windowsService) Stop() error {
	return nil
}

func (win *windowsService) Status() error {
	return nil
}

func (win *windowsService) Execute() error {
	return nil
}

func (win *windowsService) Run() error {
	return nil
}
