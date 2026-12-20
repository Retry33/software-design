package domain

type Order struct {
	id          OrderID
	userID      UserID
	amount      Amount
	description Description
	status      Status
}

func NewOrder(id OrderID, userID UserID, amount Amount, description Description) (*Order, error) {
	return RestoreOrder(id, userID, amount, description, StatusNew)
}

func RestoreOrder(id OrderID, userID UserID, amount Amount, description Description, status Status) (*Order, error) {
	if id.Value() == "" {
		return nil, ErrInvalidOrderID
	}
	if userID.Value() == "" {
		return nil, ErrInvalidUserID
	}
	if amount.Value() <= 0 {
		return nil, ErrInvalidAmount
	}
	if description.Value() == "" {
		return nil, ErrInvalidDescription
	}
	if !status.valid() {
		return nil, ErrInvalidStatus
	}
	return &Order{
		id:          id,
		userID:      userID,
		amount:      amount,
		description: description,
		status:      status,
	}, nil
}

func (o *Order) ID() OrderID {
	return o.id
}

func (o *Order) UserID() UserID {
	return o.userID
}

func (o *Order) Amount() Amount {
	return o.amount
}

func (o *Order) Description() Description {
	return o.description
}

func (o *Order) Status() Status {
	return o.status
}

func (o *Order) ApplyPayment(success bool) bool {
	if o.status != StatusNew {
		return false
	}
	if success {
		o.status = StatusFinished
	} else {
		o.status = StatusCancelled
	}
	return true
}
