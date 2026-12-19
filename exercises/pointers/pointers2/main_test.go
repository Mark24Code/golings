// pointers2
// 传递 *struct 可以让函数修改调用者的结构体。Go 会
// 自动解引用，所以即使 a 是指针，你也可以直接写 a.Field。

// I AM NOT DONE
package main_test

import "testing"

type Account struct {
	Balance int
}

// deposit 将 amount 加到账户余额上，修改原始账户。
func deposit(a *Account, amount int) {
	// FIXME：通过指针将 amount 加到余额上。
}

func TestDeposit(t *testing.T) {
	acc := Account{Balance: 100}
	deposit(&acc, 50)
	if acc.Balance != 150 {
		t.Errorf("want 150, got %d", acc.Balance)
	}
}
