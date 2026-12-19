// primitive_types1
// 在第二次检查之前切换一个布尔值。
//
// bool 可以重新赋值；这里商店开门，然后关门，所以每次检查恰好
// 触发一次。

// I AM NOT DONE
package main_test

import (
	"reflect"
	"testing"
)

// storeMessages 返回商店每次通过检查时的消息。
func storeMessages() []string {
	var msgs []string

	storeIsOpen := true
	if storeIsOpen {
		msgs = append(msgs, "The store is open, let's buy some clothes!")
	}

	// FIXME：商店现在关门了 —— 在下一次检查之前更新 storeIsOpen。
	storeIsOpen

	if !storeIsOpen {
		msgs = append(msgs, "Oh no, let's buy some clothes online!")
	}

	return msgs
}

func TestStoreMessages(t *testing.T) {
	want := []string{
		"The store is open, let's buy some clothes!",
		"Oh no, let's buy some clothes online!",
	}
	if got := storeMessages(); !reflect.DeepEqual(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}
