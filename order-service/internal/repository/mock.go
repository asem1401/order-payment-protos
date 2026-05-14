package repository

import "order-service/internal/domain"

type MockRepo struct {
	data map[string]domain.Order
}

func NewMockRepo() *MockRepo {
	return &MockRepo{
		data: make(map[string]domain.Order),
	}
}

func (r *MockRepo) Save(order domain.Order) {
	r.data[order.ID] = order
}

func (r *MockRepo) GetByID(id string) domain.Order {
	return r.data[id]
}