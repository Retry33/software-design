package application

import (
	"context"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
)

func (s *Service) CreateAccount(ctx context.Context, user string) (AccountView, error) {
	id, err := domain.NewUserID(user)
	if err != nil {
		return AccountView{}, err
	}
	account, err := domain.NewAccount(id)
	if err != nil {
		return AccountView{}, err
	}
	if err := s.store.CreateAccount(ctx, account); err != nil {
		return AccountView{}, err
	}
	return toAccountView(account), nil
}

func (s *Service) Balance(ctx context.Context, user string) (AccountView, error) {
	id, err := domain.NewUserID(user)
	if err != nil {
		return AccountView{}, err
	}
	account, err := s.store.AccountByUser(ctx, id)
	if err != nil {
		return AccountView{}, err
	}
	return toAccountView(account), nil
}

func (s *Service) TopUp(ctx context.Context, cmd TopUpCommand) (AccountView, error) {
	id, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return AccountView{}, err
	}
	amount, err := domain.NewMoney(cmd.Amount)
	if err != nil {
		return AccountView{}, err
	}
	var view AccountView
	err = s.store.InTransaction(ctx, func(tx Transaction) error {
		account, err := tx.LockAccount(ctx, id)
		if err != nil {
			return err
		}
		if err := account.TopUp(amount); err != nil {
			return err
		}
		view = toAccountView(account)
		return tx.SaveAccount(ctx, account)
	})
	if err != nil {
		return AccountView{}, err
	}
	return view, nil
}
