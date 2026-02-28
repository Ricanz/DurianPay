package usecase

import (
	"github.com/durianpay/fullstack-boilerplate/internal/entity"
	"github.com/durianpay/fullstack-boilerplate/internal/module/payment/repository"
)

type PaymentUsecase interface {
	List(params repository.ListParams) ([]entity.Payment, error)
}

type Payment struct {
	repo repository.PaymentRepository
}

func NewPaymentUsecase(repo repository.PaymentRepository) *Payment {
	return &Payment{repo: repo}
}

func (p *Payment) List(params repository.ListParams) ([]entity.Payment, error) {
	if params.Status != "" {
		switch params.Status {
		case "completed", "processing", "failed":
			// ok
		default:
			return nil, entity.ErrorBadRequest("invalid status")
		}
	}
	return p.repo.List(params)
}
