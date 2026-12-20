package domain

import "github.com/google/uuid"

type OrderID struct {
	value string
}

func GenerateOrderID() OrderID {
	return OrderID{value: uuid.NewString()}
}

func NewOrderID(value string) (OrderID, error) {
	id, err := uuid.Parse(value)
	if err != nil || len(value) != 36 || id == uuid.Nil {
		return OrderID{}, ErrInvalidOrderID
	}
	return OrderID{value: id.String()}, nil
}

func (id OrderID) Value() string {
	return id.value
}
