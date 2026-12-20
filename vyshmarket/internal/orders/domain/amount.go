package domain

type Amount struct {
	kopecks int64
}

func NewAmount(kopecks int64) (Amount, error) {
	if kopecks <= 0 {
		return Amount{}, ErrInvalidAmount
	}
	return Amount{kopecks: kopecks}, nil
}

func (a Amount) Value() int64 {
	return a.kopecks
}
