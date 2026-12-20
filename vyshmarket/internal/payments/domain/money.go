package domain

type Money struct {
	kopecks int64
}

func NewMoney(kopecks int64) (Money, error) {
	if kopecks <= 0 {
		return Money{}, ErrInvalidAmount
	}
	return Money{kopecks: kopecks}, nil
}

func (m Money) Value() int64 {
	return m.kopecks
}
