package OutputForts

type ForCheckingValidPhysicalAddress interface {
	IsPhysicalAddressValid(addr string) (bool, error)
}