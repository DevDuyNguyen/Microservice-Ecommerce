package InputPorts

type ForManagingBootstrapAdmin interface {
	CreateBootStrapAdmin(name string, password string) error
	DeactivateBootstrapAdmin(name string) error
	ReactivateBootstrapAdmin(name string) error
	RemoveBootstrapAdmin(name string) error
}
