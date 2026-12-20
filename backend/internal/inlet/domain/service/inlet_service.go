package service

//go:generate mockgen -destination=mocks/inlet_service.go -package=mocks . IInletService
type IInletService interface {
}

type ServiceDeps struct {
}

type InletServiceImpl struct {
}

func NewInletService(deps ServiceDeps) IInletService {
	return &InletServiceImpl{}
}
