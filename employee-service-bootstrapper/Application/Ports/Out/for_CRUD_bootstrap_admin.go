package OutputPorts

type ForCRUDBootstrapAdmin interface {
	IsThereAnyBootStrap() (bool, error)
	CreateBootstrapAdmin(name string, hashed_pass string) error
	DeactivateBootstrapAdmin(name string) error
	ReactivateBootstrapAdmin(name string) error
	RemoveBootstrapAdmin(name string) error
}